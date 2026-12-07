package gitcli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPushStagedToBareRepo(t *testing.T) {
	if !Available() {
		t.Skip("git not installed")
	}
	bare := t.TempDir()
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	stage := t.TempDir()
	os.MkdirAll(filepath.Join(stage, "android"), 0755)
	os.WriteFile(filepath.Join(stage, "android", "gradlew"), []byte("#!/bin/sh\n"), 0644)
	os.WriteFile(filepath.Join(stage, "pubspec.yaml"), []byte("name: a\n"), 0644)
	// would be dropped by a plain `git add -A` because of .gitignore
	os.WriteFile(filepath.Join(stage, ".gitignore"), []byte("secret.env\n"), 0644)
	os.WriteFile(filepath.Join(stage, "secret.env"), []byte("A=1\n"), 0644)

	sha, err := PushStaged(stage, bare, "tok123", "main", "msg", []string{"android/gradlew"})
	if err != nil {
		t.Fatal(err)
	}
	if len(sha) != 40 {
		t.Fatalf("sha = %q", sha)
	}
	out, err := exec.Command("git", "--git-dir", bare, "ls-tree", "-r", "main").CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
	tree := string(out)
	if !strings.Contains(tree, "100755 blob") || !strings.Contains(tree, "android/gradlew") {
		t.Errorf("gradlew not executable:\n%s", tree)
	}
	if !strings.Contains(tree, "secret.env") {
		t.Errorf("files matching .gitignore must still be pushed:\n%s", tree)
	}
}

func TestBuildAuthURL(t *testing.T) {
	got := BuildAuthURL("https://github.com/o/r.git", "T")
	if got != "https://x-access-token:T@github.com/o/r.git" {
		t.Error(got)
	}
	if BuildAuthURL("/tmp/x", "T") != "/tmp/x" {
		t.Error("non-https must be untouched")
	}
}
