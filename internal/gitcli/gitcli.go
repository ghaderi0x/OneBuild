// Package gitcli pushes a project to GitHub with the system git. It never
// touches the user's own repository: files are copied into a throw-away
// staging directory which gets its own fresh .git.
package gitcli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func BuildAuthURL(cloneURL, token string) string {
	const prefix = "https://"
	if strings.HasPrefix(cloneURL, prefix) {
		return prefix + "x-access-token:" + token + "@" + strings.TrimPrefix(cloneURL, prefix)
	}
	return cloneURL
}

// baseArgs neutralises user/global git configuration that would otherwise
// break an automated commit or push (signing, hooks templates, credential
// helpers that open pop-ups, CRLF conversion, ...).
var baseArgs = []string{
	"-c", "user.name=OneBuild",
	"-c", "user.email=onebuild@users.noreply.github.com",
	"-c", "commit.gpgsign=false",
	"-c", "tag.gpgsign=false",
	"-c", "core.autocrlf=false",
	"-c", "core.safecrlf=false",
	"-c", "core.longpaths=true",
	"-c", "core.fsmonitor=false",
	"-c", "credential.helper=",
	"-c", "http.postBuffer=524288000",
}

func scrub(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "***")
}

func run(ctx context.Context, dir, secret string, args ...string) (string, error) {
	full := append(append([]string{}, baseArgs...), args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GCM_INTERACTIVE=never",
		"GIT_ASKPASS=echo",
		"LC_ALL=C",
	)
	out, err := cmd.CombinedOutput()
	text := scrub(string(out), secret)
	if err != nil {
		return text, fmt.Errorf("git %s: %w", args[0], err)
	}
	return text, nil
}

// lastLines returns the last n non-empty lines of s, for readable errors.
func lastLines(s string, n int) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, strings.TrimSpace(l))
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}

// PushStaged turns stageDir (already filled with the files to publish) into
// a one-commit repository and force-pushes it to branch. execPaths lists
// files that must carry the executable bit (needed on Windows, where the
// file system has no such bit). It returns the commit SHA.
func PushStaged(stageDir, cloneURL, token, branch, message string, execPaths []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	step := func(args ...string) (string, error) {
		out, err := run(ctx, stageDir, token, args...)
		if err != nil {
			return out, fmt.Errorf("%w: %s", err, lastLines(out, 3))
		}
		return out, nil
	}

	if _, err := step("init", "--template="); err != nil {
		return "", err
	}
	if _, err := step("symbolic-ref", "HEAD", "refs/heads/"+branch); err != nil {
		return "", err
	}
	// -f: the project's own .gitignore must not drop files that OneBuild
	// already decided to upload.
	if _, err := step("add", "-A", "-f"); err != nil {
		return "", err
	}
	for start := 0; start < len(execPaths); start += 50 {
		end := start + 50
		if end > len(execPaths) {
			end = len(execPaths)
		}
		args := append([]string{"update-index", "--chmod=+x", "--"}, execPaths[start:end]...)
		if _, err := step(args...); err != nil {
			return "", err
		}
	}
	if _, err := step("commit", "--no-verify", "-q", "-m", message); err != nil {
		return "", err
	}

	pushURL := BuildAuthURL(cloneURL, token)
	if _, err := step("push", "--force", pushURL, "HEAD:refs/heads/"+branch); err != nil {
		return "", err
	}

	out, err := step("rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
