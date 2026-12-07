package cmd

import (
	"path/filepath"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"My Cool App":    "my-cool-app",
		"  spaced  ":     "spaced",
		"app_name-1":     "app_name-1",
		"":               "flutter-app",
		"فارسی":          "flutter-app",
		"weird!!name??":  "weird-name",
		"UPPER.case.app": "upper-case-app",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseGitHubRepo(t *testing.T) {
	cases := []struct {
		in, owner, repo string
		wantErr         bool
	}{
		{"owner/repo", "owner", "repo", false},
		{"owner/repo/", "owner", "repo", false},
		{"owner/repo.git", "owner", "repo", false},
		{"owner/my.app", "owner", "my.app", false},
		{"https://github.com/owner/repo", "owner", "repo", false},
		{"https://github.com/owner/repo.git", "owner", "repo", false},
		{"https://github.com/owner/my.app", "owner", "my.app", false},
		{"https://github.com/owner/repo/tree/main/app", "owner", "repo", false},
		{"https://github.com/owner/repo?tab=readme", "owner", "repo", false},
		{"git@github.com:owner/repo.git", "owner", "repo", false},
		{"  https://github.com/owner/repo  ", "owner", "repo", false},
		{"", "", "", true},
		{"justaname", "", "", true},
		{"https://github.com/owner", "", "", true},
	}
	for _, c := range cases {
		o, r, err := parseGitHubRepo(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("parseGitHubRepo(%q) err = %v, wantErr %v", c.in, err, c.wantErr)
			continue
		}
		if o != c.owner || r != c.repo {
			t.Errorf("parseGitHubRepo(%q) = %q/%q, want %q/%q", c.in, o, r, c.owner, c.repo)
		}
	}
}

func TestCleanPathStripsQuotes(t *testing.T) {
	dir := t.TempDir()
	for _, in := range []string{dir, `"` + dir + `"`, `'` + dir + `'`, "  " + dir + "  "} {
		if got := cleanPath(in); got != filepath.Clean(dir) {
			t.Errorf("cleanPath(%q) = %q, want %q", in, got, dir)
		}
	}
}
