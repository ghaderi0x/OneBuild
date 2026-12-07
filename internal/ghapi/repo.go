package ghapi

import (
	"fmt"
	"net/url"
	"time"
)

type Repo struct {
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	HTMLURL       string `json:"html_url"`
	CloneURL      string `json:"clone_url"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	Archived      bool   `json:"archived"`
	Permissions   struct {
		Push bool `json:"push"`
	} `json:"permissions"`
}

type createRepoRequest struct {
	Name        string `json:"name"`
	Private     bool   `json:"private"`
	AutoInit    bool   `json:"auto_init"`
	Description string `json:"description"`
}

func (c *Client) CreateRepo(name string, private bool, description string) (*Repo, error) {
	var repo Repo
	req := createRepoRequest{Name: name, Private: private, AutoInit: true, Description: description}
	// Not retried: a retry after a lost response would fail with "name already exists".
	if err := c.PostOnce("/user/repos", req, &repo); err != nil {
		return nil, err
	}
	if repo.DefaultBranch == "" {
		repo.DefaultBranch = "main"
	}
	return &repo, nil
}

func (c *Client) GetRepo(owner, name string) (*Repo, error) {
	var repo Repo
	if err := c.Get(fmt.Sprintf("/repos/%s/%s", url.PathEscape(owner), url.PathEscape(name)), &repo); err != nil {
		return nil, err
	}
	return &repo, nil
}

// RepoExists reports whether owner/name exists. Only a definite 404 means
// "does not exist"; any other failure (network, auth, rate limit) is returned
// as an error so callers don't guess.
func (c *Client) RepoExists(owner, name string) (bool, error) {
	_, err := c.GetRepo(owner, name)
	if err == nil {
		return true, nil
	}
	if isNotFound(err) {
		return false, nil
	}
	return false, err
}

// WaitForBranch blocks until the branch of a freshly created repository can
// be read (auto_init is asynchronous on GitHub's side).
func (c *Client) WaitForBranch(owner, repo, branch string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		var ref refResponse
		last = c.Get(fmt.Sprintf("/repos/%s/%s/git/ref/heads/%s", owner, repo, branch), &ref)
		if last == nil {
			return nil
		}
		time.Sleep(1500 * time.Millisecond)
	}
	return fmt.Errorf("repository was created but its %q branch is not ready: %w", branch, last)
}

type secretsListResponse struct {
	TotalCount int      `json:"total_count"`
	Secrets    []Secret `json:"secrets"`
}

type Secret struct {
	Name string `json:"name"`
}

func (c *Client) ListSecretNames(owner, repo string) ([]string, error) {
	var names []string
	for page := 1; page <= 10; page++ {
		var resp secretsListResponse
		if err := c.Get(fmt.Sprintf("/repos/%s/%s/actions/secrets?per_page=100&page=%d", owner, repo, page), &resp); err != nil {
			return nil, err
		}
		for _, s := range resp.Secrets {
			names = append(names, s.Name)
		}
		if len(names) >= resp.TotalCount || len(resp.Secrets) == 0 {
			break
		}
	}
	return names, nil
}

func (c *Client) HasAllSecrets(owner, repo string, required []string) ([]string, error) {
	existing, err := c.ListSecretNames(owner, repo)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, n := range existing {
		have[n] = true
	}
	var missing []string
	for _, n := range required {
		if !have[n] {
			missing = append(missing, n)
		}
	}
	return missing, nil
}
