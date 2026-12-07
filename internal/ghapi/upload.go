package ghapi

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"onebuild/internal/fsutil"
)

type blobRequest struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

type blobResponse struct {
	Sha string `json:"sha"`
}

type refResponse struct {
	Object struct {
		Sha string `json:"sha"`
	} `json:"object"`
}

type commitResponse struct {
	Sha  string `json:"sha"`
	Tree struct {
		Sha string `json:"sha"`
	} `json:"tree"`
}

// treeEntry is either a reference to an existing blob (Sha) or, for text
// files, carries its content inline so no separate blob request is needed.
type treeEntry struct {
	Path    string  `json:"path"`
	Mode    string  `json:"mode"`
	Type    string  `json:"type"`
	Sha     *string `json:"sha,omitempty"`
	Content *string `json:"content,omitempty"`
}

type createTreeRequest struct {
	BaseTree string      `json:"base_tree,omitempty"`
	Tree     []treeEntry `json:"tree"`
}

type treeResponse struct {
	Sha string `json:"sha"`
}

type createCommitRequest struct {
	Message string   `json:"message"`
	Tree    string   `json:"tree"`
	Parents []string `json:"parents"`
}

type createCommitResponse struct {
	Sha string `json:"sha"`
}

type updateRefRequest struct {
	Sha   string `json:"sha"`
	Force bool   `json:"force"`
}

type UploadProgress func(stage string, done, total int)

// UploadFile is one file for UploadFilesAPI. Either AbsPath (read from disk,
// with line-ending normalisation) or Content is used.
type UploadFile struct {
	Entry   fsutil.FileEntry
	Content []byte // when Entry.AbsPath == ""
}

const (
	maxTreeBatchBytes   = 3 * 1024 * 1024
	maxTreeBatchEntries = 400
	uploadWorkers       = 4
)

func modeFor(exec bool) string {
	if exec {
		return "100755"
	}
	return "100644"
}

// UploadFilesAPI commits files to branch using only the REST API (used when
// git is not installed, or as a fallback when a git push fails). Text files
// are sent inline inside tree requests (a handful of calls for the whole
// project); only binary files need one blob request each. This keeps the
// request count far below GitHub's content-creation rate limit.
func (c *Client) UploadFilesAPI(owner, repo, branch string, files []UploadFile, commitMessage string, progress UploadProgress) (string, error) {
	if len(files) == 0 {
		return "", fmt.Errorf("no files to upload")
	}
	report := func(stage string, done, total int) {
		if progress != nil {
			progress(stage, done, total)
		}
	}
	total := len(files)
	var done int64

	entries := make([]treeEntry, total)
	type binJob struct {
		idx  int
		data []byte
	}
	var binJobs []binJob
	var batches [][]int // indexes of inline text entries, grouped
	var curBatch []int
	curBytes := 0

	for i, f := range files {
		var data []byte
		var err error
		if f.Entry.AbsPath != "" {
			data, err = fsutil.ReadContent(f.Entry)
			if err != nil {
				return "", fmt.Errorf("reading %s: %w", f.Entry.RelPath, err)
			}
		} else {
			data = f.Content
		}
		mode := modeFor(f.Entry.Exec)
		if len(data) > 0 && fsutil.IsText(data) {
			s := string(data)
			entries[i] = treeEntry{Path: f.Entry.RelPath, Mode: mode, Type: "blob", Content: &s}
			if curBytes+len(data) > maxTreeBatchBytes || len(curBatch) >= maxTreeBatchEntries {
				if len(curBatch) > 0 {
					batches = append(batches, curBatch)
				}
				curBatch, curBytes = nil, 0
			}
			curBatch = append(curBatch, i)
			curBytes += len(data)
		} else {
			entries[i] = treeEntry{Path: f.Entry.RelPath, Mode: mode, Type: "blob"}
			binJobs = append(binJobs, binJob{idx: i, data: data})
		}
	}
	if len(curBatch) > 0 {
		batches = append(batches, curBatch)
	}

	// Binary files: one blob each, a few in parallel.
	if len(binJobs) > 0 {
		var wg sync.WaitGroup
		var mu sync.Mutex
		var firstErr error
		jobs := make(chan binJob)
		for w := 0; w < uploadWorkers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range jobs {
					mu.Lock()
					failed := firstErr != nil
					mu.Unlock()
					if failed {
						continue
					}
					var blob blobResponse
					err := c.Post(fmt.Sprintf("/repos/%s/%s/git/blobs", owner, repo), blobRequest{
						Content:  base64.StdEncoding.EncodeToString(j.data),
						Encoding: "base64",
					}, &blob)
					if err != nil {
						mu.Lock()
						if firstErr == nil {
							firstErr = fmt.Errorf("uploading %s: %w", files[j.idx].Entry.RelPath, err)
						}
						mu.Unlock()
						continue
					}
					sha := blob.Sha
					entries[j.idx].Sha = &sha
					report("upload", int(atomic.AddInt64(&done, 1)), total)
				}
			}()
		}
		for _, j := range binJobs {
			jobs <- j
		}
		close(jobs)
		wg.Wait()
		if firstErr != nil {
			return "", firstErr
		}
	}

	baseCommitSha, err := c.branchHead(owner, repo, branch)
	if err != nil {
		return "", err
	}
	var baseCommit commitResponse
	if err := c.Get(fmt.Sprintf("/repos/%s/%s/git/commits/%s", owner, repo, baseCommitSha), &baseCommit); err != nil {
		return "", fmt.Errorf("reading base commit: %w", err)
	}

	// Binary entries (already hold blob SHAs) go in the first tree request,
	// text entries follow in size-limited batches, each building on the last.
	treeSha := baseCommit.Tree.Sha
	var binEntries []treeEntry
	for _, j := range binJobs {
		binEntries = append(binEntries, entries[j.idx])
	}
	post := func(batch []treeEntry) error {
		var t treeResponse
		if err := c.Post(fmt.Sprintf("/repos/%s/%s/git/trees", owner, repo), createTreeRequest{BaseTree: treeSha, Tree: batch}, &t); err != nil {
			return fmt.Errorf("creating tree: %w", err)
		}
		treeSha = t.Sha
		return nil
	}
	for start := 0; start < len(binEntries); start += maxTreeBatchEntries {
		end := start + maxTreeBatchEntries
		if end > len(binEntries) {
			end = len(binEntries)
		}
		if err := post(binEntries[start:end]); err != nil {
			return "", err
		}
	}
	for _, idxs := range batches {
		batch := make([]treeEntry, 0, len(idxs))
		for _, i := range idxs {
			batch = append(batch, entries[i])
		}
		if err := post(batch); err != nil {
			return "", err
		}
		report("upload", int(atomic.AddInt64(&done, int64(len(idxs)))), total)
	}

	var newCommit createCommitResponse
	if err := c.Post(fmt.Sprintf("/repos/%s/%s/git/commits", owner, repo), createCommitRequest{
		Message: commitMessage,
		Tree:    treeSha,
		Parents: []string{baseCommitSha},
	}, &newCommit); err != nil {
		return "", fmt.Errorf("creating commit: %w", err)
	}

	if err := c.Patch(fmt.Sprintf("/repos/%s/%s/git/refs/heads/%s", owner, repo, branch), updateRefRequest{
		Sha:   newCommit.Sha,
		Force: false,
	}, nil); err != nil {
		return "", fmt.Errorf("updating branch ref: %w", err)
	}
	return newCommit.Sha, nil
}

// branchHead returns the commit SHA at the tip of branch, waiting briefly if
// the branch of a just-created repository is not visible yet.
func (c *Client) branchHead(owner, repo, branch string) (string, error) {
	var lastErr error
	for i := 0; i < 10; i++ {
		var ref refResponse
		lastErr = c.Get(fmt.Sprintf("/repos/%s/%s/git/ref/heads/%s", owner, repo, branch), &ref)
		if lastErr == nil {
			return ref.Object.Sha, nil
		}
		if !isStatus(lastErr, 404, 409) {
			break
		}
		time.Sleep(1500 * time.Millisecond)
	}
	return "", fmt.Errorf("reading base branch: %w", lastErr)
}

// UpsertFile creates or updates a single file and returns the new commit SHA.
func (c *Client) UpsertFile(owner, repo, branch, path, content, message string) (string, error) {
	type getContentResponse struct {
		Sha string `json:"sha"`
	}
	var existing getContentResponse
	getErr := c.Get(fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", owner, repo, escapePath(path), url.QueryEscape(branch)), &existing)
	if getErr != nil && !isNotFound(getErr) {
		return "", getErr
	}

	type putContentRequest struct {
		Message string `json:"message"`
		Content string `json:"content"`
		Branch  string `json:"branch"`
		Sha     string `json:"sha,omitempty"`
	}
	type putContentResponse struct {
		Commit struct {
			Sha string `json:"sha"`
		} `json:"commit"`
	}
	req := putContentRequest{
		Message: message,
		Content: base64.StdEncoding.EncodeToString([]byte(content)),
		Branch:  branch,
	}
	if getErr == nil {
		req.Sha = existing.Sha
	}
	var resp putContentResponse
	if err := c.Put(fmt.Sprintf("/repos/%s/%s/contents/%s", owner, repo, escapePath(path)), req, &resp); err != nil {
		return "", err
	}
	return resp.Commit.Sha, nil
}
