package ghapi

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
)

type contentResponse struct {
	Type     string `json:"type"`
	Encoding string `json:"encoding"`
	Content  string `json:"content"`
	Sha      string `json:"sha"`
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}

// GetFile returns the text of a (small) file in a repository, or an error
// that satisfies IsNotFound when it does not exist.
func (c *Client) GetFile(owner, repo, ref, path string) (string, error) {
	var resp contentResponse
	err := c.Get(fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", owner, repo, escapePath(path), url.QueryEscape(ref)), &resp)
	if err != nil {
		return "", err
	}
	if resp.Type != "file" {
		return "", fmt.Errorf("%s is not a file", path)
	}
	if resp.Encoding != "base64" {
		return resp.Content, nil
	}
	data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(resp.Content, "\n", ""))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func IsNotFound(err error) bool { return isNotFound(err) }

type treeListResponse struct {
	Truncated bool `json:"truncated"`
	Tree      []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	} `json:"tree"`
}

// ListFiles returns every file path in the repository at ref.
func (c *Client) ListFiles(owner, repo, ref string) (paths []string, truncated bool, err error) {
	var resp treeListResponse
	if err = c.Get(fmt.Sprintf("/repos/%s/%s/git/trees/%s?recursive=1", owner, repo, url.PathEscape(ref)), &resp); err != nil {
		return nil, false, err
	}
	for _, e := range resp.Tree {
		if e.Type == "blob" {
			paths = append(paths, e.Path)
		}
	}
	return paths, resp.Truncated, nil
}
