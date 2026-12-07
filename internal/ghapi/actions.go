package ghapi

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type WorkflowRun struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HeadSha    string `json:"head_sha"`
	HTMLURL    string `json:"html_url"`
	CreatedAt  string `json:"created_at"`
}

type listRunsResponse struct {
	TotalCount   int           `json:"total_count"`
	WorkflowRuns []WorkflowRun `json:"workflow_runs"`
}

// DispatchWorkflow starts a workflow_dispatch run. A workflow file that was
// committed a moment ago is not always registered yet (404/422), so this
// retries for a while.
func (c *Client) DispatchWorkflow(owner, repo, workflowFile, ref string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	endpoint := fmt.Sprintf("/repos/%s/%s/actions/workflows/%s/dispatches", owner, repo, url.PathEscape(workflowFile))
	var last error
	for {
		last = c.Post(endpoint, map[string]string{"ref": ref}, nil)
		if last == nil {
			return nil
		}
		if !isStatus(last, 404, 422) || time.Now().After(deadline) {
			return last
		}
		time.Sleep(3 * time.Second)
	}
}

// FindDispatchedRun finds the run started by DispatchWorkflow: the newest
// workflow_dispatch run of the workflow on branch created at or after since.
func (c *Client) FindDispatchedRun(owner, repo, workflowFile, branch string, since time.Time, timeout time.Duration) (*WorkflowRun, error) {
	deadline := time.Now().Add(timeout)
	cutoff := since.Add(-20 * time.Second) // tolerate clock skew
	endpoint := fmt.Sprintf("/repos/%s/%s/actions/workflows/%s/runs?event=workflow_dispatch&branch=%s&per_page=10",
		owner, repo, url.PathEscape(workflowFile), url.QueryEscape(branch))
	for time.Now().Before(deadline) {
		var resp listRunsResponse
		if err := c.Get(endpoint, &resp); err == nil {
			for i := range resp.WorkflowRuns {
				run := resp.WorkflowRuns[i]
				created, perr := time.Parse(time.RFC3339, run.CreatedAt)
				if perr == nil && !created.Before(cutoff) {
					return &run, nil
				}
			}
		}
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("timed out waiting for the workflow run to appear")
}

func (c *Client) GetRun(owner, repo string, runID int64) (*WorkflowRun, error) {
	var run WorkflowRun
	if err := c.Get(fmt.Sprintf("/repos/%s/%s/actions/runs/%d", owner, repo, runID), &run); err != nil {
		return nil, err
	}
	return &run, nil
}

func (c *Client) WaitForRun(owner, repo string, runID int64, timeout time.Duration, onTick func(*WorkflowRun)) (*WorkflowRun, error) {
	deadline := time.Now().Add(timeout)
	interval := 6 * time.Second
	failures := 0
	var lastErr error
	for time.Now().Before(deadline) {
		run, err := c.GetRun(owner, repo, runID)
		if err == nil {
			failures = 0
			if onTick != nil {
				onTick(run)
			}
			if run.Status == "completed" {
				return run, nil
			}
		} else {
			lastErr = err
			failures++
			// A revoked token or deleted repo will never recover; don't spin
			// silently until the timeout.
			if isStatus(err, 401, 403, 404) && failures >= 5 {
				return nil, fmt.Errorf("lost access to the workflow run: %w", err)
			}
		}
		time.Sleep(interval)
	}
	if lastErr != nil {
		return nil, fmt.Errorf("timed out waiting for workflow run to finish (last error: %v)", lastErr)
	}
	return nil, fmt.Errorf("timed out waiting for workflow run to finish")
}

type Job struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HTMLURL    string `json:"html_url"`
	Steps      []Step `json:"steps"`
}

type Step struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Number     int    `json:"number"`
}

type listJobsResponse struct {
	Jobs []Job `json:"jobs"`
}

func (c *Client) ListJobs(owner, repo string, runID int64) ([]Job, error) {
	var resp listJobsResponse
	if err := c.Get(fmt.Sprintf("/repos/%s/%s/actions/runs/%d/jobs?per_page=100&filter=latest", owner, repo, runID), &resp); err != nil {
		return nil, err
	}
	return resp.Jobs, nil
}

type Artifact struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	SizeInBytes        int64  `json:"size_in_bytes"`
	Expired            bool   `json:"expired"`
	ArchiveDownloadURL string `json:"archive_download_url"`
}

type listArtifactsResponse struct {
	Artifacts []Artifact `json:"artifacts"`
}

func (c *Client) ListArtifacts(owner, repo string, runID int64) ([]Artifact, error) {
	var resp listArtifactsResponse
	if err := c.Get(fmt.Sprintf("/repos/%s/%s/actions/runs/%d/artifacts?per_page=100", owner, repo, runID), &resp); err != nil {
		return nil, err
	}
	return resp.Artifacts, nil
}

func (c *Client) newDownloadRequest(rawURL string) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "onebuild-cli")
	return req, nil
}

func statusError(resp *http.Response) error {
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	msg := fmt.Sprintf("download failed with status %d", resp.StatusCode)
	if resp.StatusCode == 410 {
		msg += " (expired - GitHub deletes artifacts and logs after the retention period)"
	}
	if s := strings.TrimSpace(string(snippet)); s != "" && resp.StatusCode != 410 {
		msg += ": " + s
	}
	return fmt.Errorf("%s", msg)
}

// downloadToFile streams a GitHub download (following the redirect to blob
// storage) into destPath, retrying transient failures.
func (c *Client) downloadToFile(rawURL, destPath string) error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 3 * time.Second)
		}
		req, err := c.newDownloadRequest(rawURL)
		if err != nil {
			return err
		}
		resp, err := c.downloadClient().Do(req)
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode >= 400 {
			last = statusError(resp)
			resp.Body.Close()
			if resp.StatusCode < 500 && resp.StatusCode != 429 {
				return last
			}
			continue
		}
		f, err := os.Create(destPath)
		if err != nil {
			resp.Body.Close()
			return err
		}
		_, copyErr := io.Copy(f, resp.Body)
		resp.Body.Close()
		closeErr := f.Close()
		if copyErr != nil {
			last = copyErr
			continue
		}
		return closeErr
	}
	return last
}

func (c *Client) downloadBytes(rawURL string) ([]byte, error) {
	tmp, err := os.CreateTemp("", "onebuild-dl-*")
	if err != nil {
		return nil, err
	}
	name := tmp.Name()
	tmp.Close()
	defer os.Remove(name)
	if err := c.downloadToFile(rawURL, name); err != nil {
		return nil, err
	}
	return os.ReadFile(name)
}

// DownloadAndExtractArtifact downloads an artifact zip to a temp file and
// extracts it into destDir. It returns the extracted relative file names.
func (c *Client) DownloadAndExtractArtifact(artifact Artifact, destDir string) ([]string, error) {
	if artifact.Expired {
		return nil, fmt.Errorf("artifact expired")
	}
	tmp, err := os.CreateTemp("", "onebuild-artifact-*.zip")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)

	if err := c.downloadToFile(artifact.ArchiveDownloadURL, tmpName); err != nil {
		return nil, err
	}
	return ExtractZipFile(tmpName, destDir)
}

func (c *Client) DownloadJobLogsText(owner, repo string, jobID int64) (string, error) {
	data, err := c.downloadBytes(fmt.Sprintf("%s/repos/%s/%s/actions/jobs/%d/logs", apiBase, owner, repo, jobID))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *Client) DownloadRunLogsText(owner, repo string, runID int64) (string, error) {
	data, err := c.downloadBytes(fmt.Sprintf("%s/repos/%s/%s/actions/runs/%d/logs", apiBase, owner, repo, runID))
	if err != nil {
		return "", err
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	for _, f := range reader.File {
		rc, err := f.Open()
		if err != nil {
			continue
		}
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			continue
		}
		buf.WriteString("\n--- ")
		buf.WriteString(f.Name)
		buf.WriteString(" ---\n")
		buf.Write(content)
	}
	return buf.String(), nil
}

func safeZipName(name string) (string, bool) {
	name = strings.ReplaceAll(name, "\\", "/")
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") || filepath.IsAbs(clean) {
		return "", false
	}
	// Windows drive letters (C:foo)
	if len(clean) >= 2 && clean[1] == ':' {
		return "", false
	}
	return clean, true
}

// ExtractZipFile extracts a zip into destDir (rejecting path traversal) and
// keeps executable bits recorded in the archive.
func ExtractZipFile(zipPath, destDir string) ([]string, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	var names []string
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		clean, ok := safeZipName(f.Name)
		if !ok {
			continue
		}
		dest := filepath.Join(destDir, filepath.FromSlash(clean))
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return nil, err
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		perm := os.FileMode(0644)
		if f.Mode()&0111 != 0 {
			perm = 0755
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
		if err != nil {
			rc.Close()
			return nil, err
		}
		_, copyErr := io.Copy(out, rc)
		rc.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return nil, copyErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		names = append(names, clean)
	}
	return names, nil
}

// ExtractZip is kept for callers that already hold the archive in memory.
func ExtractZip(data []byte, writeFile func(name string, content []byte) error) ([]string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range reader.File {
		if f.FileInfo().IsDir() {
			continue
		}
		clean, ok := safeZipName(f.Name)
		if !ok {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		if err := writeFile(clean, content); err != nil {
			return nil, err
		}
		names = append(names, clean)
	}
	return names, nil
}
