package ghapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// apiBase is a variable so tests can point the client at a local server.
var apiBase = "https://api.github.com"

type Client struct {
	Token string
	HTTP  *http.Client // for API calls (overall timeout)
	// Scopes is the X-OAuth-Scopes header of the last response (classic
	// tokens only; empty for fine-grained tokens).
	Scopes string
}

func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 60 * time.Second
	return t
}

func stripAuthOnCrossHost(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if len(via) > 0 && req.URL.Host != via[0].URL.Host {
		req.Header.Del("Authorization")
	}
	return nil
}

func NewClient(token string) *Client {
	return &Client{
		Token: token,
		HTTP: &http.Client{
			Timeout:       120 * time.Second,
			Transport:     newTransport(),
			CheckRedirect: stripAuthOnCrossHost,
		},
	}
}

// downloadClient has no overall timeout: artifacts can be hundreds of MB and
// a fixed deadline would abort slow-but-working downloads.
func (c *Client) downloadClient() *http.Client {
	return &http.Client{
		Transport:     newTransport(),
		CheckRedirect: stripAuthOnCrossHost,
	}
}

type APIError struct {
	StatusCode int
	Message    string
	Body       string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("GitHub API error (%d)", e.StatusCode)
	if e.Message != "" {
		msg = fmt.Sprintf("GitHub API error (%d): %s", e.StatusCode, e.Message)
	}
	switch e.StatusCode {
	case 401:
		msg += " - your token is invalid or expired; run: onebuild auth login"
	case 403:
		if e.isRateLimit() {
			msg += " - GitHub rate limit reached, try again in a few minutes"
		} else if strings.Contains(strings.ToLower(e.Message), "resource not accessible") {
			msg += " - your token is missing a permission (classic tokens need the repo and workflow scopes)"
		}
	}
	return msg
}

func (e *APIError) isRateLimit() bool {
	if e.StatusCode == 429 {
		return true
	}
	if e.StatusCode != 403 {
		return false
	}
	m := strings.ToLower(e.Message)
	return e.RetryAfter > 0 || strings.Contains(m, "rate limit") || strings.Contains(m, "abuse")
}

func isNotFound(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.StatusCode == 404
}

func isStatus(err error, codes ...int) bool {
	var ae *APIError
	if !errors.As(err, &ae) {
		return false
	}
	for _, c := range codes {
		if ae.StatusCode == c {
			return true
		}
	}
	return false
}

func retryDelay(attempt int, ae *APIError) time.Duration {
	if ae != nil && ae.RetryAfter > 0 {
		if ae.RetryAfter > 90*time.Second {
			return 90 * time.Second
		}
		return ae.RetryAfter
	}
	if ae != nil && ae.isRateLimit() {
		return 30 * time.Second
	}
	d := time.Duration(1<<uint(attempt)) * 2 * time.Second // 2s, 4s, 8s...
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}

func shouldRetry(err error) (bool, *APIError) {
	var ae *APIError
	if errors.As(err, &ae) {
		if ae.StatusCode >= 500 || ae.isRateLimit() {
			return true, ae
		}
		return false, ae
	}
	// network level failure (timeout, connection reset, DNS blip...)
	var ne net.Error
	if errors.As(err, &ne) || errors.Is(err, io.ErrUnexpectedEOF) || strings.Contains(err.Error(), "connection reset") ||
		strings.Contains(err.Error(), "EOF") {
		return true, nil
	}
	return false, nil
}

const maxAttempts = 5

func (c *Client) do(method, path string, body interface{}, out interface{}, retry bool) error {
	var payload []byte
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = data
	}
	attempts := 1
	if retry {
		attempts = maxAttempts
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		err := c.once(method, path, payload, out)
		if err == nil {
			return nil
		}
		lastErr = err
		again, ae := shouldRetry(err)
		if !again || attempt == attempts-1 {
			break
		}
		time.Sleep(retryDelay(attempt, ae))
	}
	return lastErr
}

func (c *Client) once(method, path string, payload []byte, out interface{}) error {
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}

	url := path
	if !strings.HasPrefix(path, "https://") && !strings.HasPrefix(path, "http://") {
		url = apiBase + path
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "onebuild-cli")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if s := resp.Header.Get("X-OAuth-Scopes"); s != "" {
		c.Scopes = s
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
		var parsed struct {
			Message string `json:"message"`
		}
		if jsonErr := json.Unmarshal(respBody, &parsed); jsonErr == nil {
			apiErr.Message = parsed.Message
		}
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if secs, convErr := strconv.Atoi(ra); convErr == nil {
				apiErr.RetryAfter = time.Duration(secs) * time.Second
			}
		} else if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			if reset, convErr := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); convErr == nil {
				if wait := time.Until(time.Unix(reset, 0)) + time.Second; wait > 0 {
					apiErr.RetryAfter = wait
				}
			}
		}
		return apiErr
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) Get(path string, out interface{}) error {
	return c.do(http.MethodGet, path, nil, out, true)
}

func (c *Client) Post(path string, body interface{}, out interface{}) error {
	return c.do(http.MethodPost, path, body, out, true)
}

// PostOnce is for requests that must not be repeated (e.g. creating a repo).
func (c *Client) PostOnce(path string, body interface{}, out interface{}) error {
	return c.do(http.MethodPost, path, body, out, false)
}

func (c *Client) Put(path string, body interface{}, out interface{}) error {
	return c.do(http.MethodPut, path, body, out, true)
}

func (c *Client) Patch(path string, body interface{}, out interface{}) error {
	return c.do(http.MethodPatch, path, body, out, true)
}

func (c *Client) Delete(path string) error {
	return c.do(http.MethodDelete, path, nil, nil, true)
}

type User struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

func (c *Client) CurrentUser() (*User, error) {
	var u User
	if err := c.Get("/user", &u); err != nil {
		return nil, err
	}
	if u.Name == "" {
		u.Name = u.Login
	}
	return &u, nil
}

// MissingScopes lists required OAuth scopes a classic token does not have.
// Fine-grained tokens do not report scopes, in which case nothing is returned.
func (c *Client) MissingScopes(required ...string) []string {
	if c.Scopes == "" {
		return nil
	}
	have := map[string]bool{}
	for _, s := range strings.Split(c.Scopes, ",") {
		have[strings.TrimSpace(s)] = true
	}
	var missing []string
	for _, r := range required {
		if !have[r] {
			missing = append(missing, r)
		}
	}
	return missing
}
