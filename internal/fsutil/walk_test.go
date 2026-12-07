package fsutil

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

func write(t *testing.T, root, rel, content string, mode os.FileMode) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func names(res *Result) []string {
	var out []string
	for _, f := range res.Files {
		out = append(out, f.RelPath)
	}
	sort.Strings(out)
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestCollectFilesIgnoreRules(t *testing.T) {
	root := t.TempDir()
	write(t, root, "pubspec.yaml", "name: a", 0644)
	write(t, root, "lib/main.dart", "void main(){}", 0644)
	// A SOURCE directory that happens to be called build must be kept.
	write(t, root, "lib/features/build/build_page.dart", "class B {}", 0644)
	// Real build outputs must be dropped.
	write(t, root, "build/app/out.apk", "x", 0644)
	write(t, root, "android/build/x", "x", 0644)
	write(t, root, "android/app/build/y", "x", 0644)
	write(t, root, "packages/core/pubspec.yaml", "name: core", 0644)
	write(t, root, "packages/core/build/z", "x", 0644)
	// Machine specific files.
	write(t, root, "android/local.properties", "sdk.dir=C:\\\\Users\\\\me", 0644)
	write(t, root, "ios/Flutter/Generated.xcconfig", "FLUTTER_ROOT=/Users/me", 0644)
	write(t, root, "linux/flutter/ephemeral/.plugin_symlinks/x/y", "x", 0644)
	write(t, root, ".dart_tool/package_config.json", "{}", 0644)
	write(t, root, ".git/HEAD", "ref", 0644)
	write(t, root, "ios/Pods/Pod.swift", "x", 0644)
	write(t, root, "android/app/src/main/AndroidManifest.xml", "<manifest/>", 0644)
	write(t, root, "android/gradlew", "#!/bin/sh\r\necho hi\r\n", 0644)
	write(t, root, "scripts/run.sh", "echo", 0644)
	write(t, root, "android/key.properties", "storePassword=x", 0644)

	res, err := CollectFiles(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := names(res)

	mustHave := []string{"pubspec.yaml", "lib/main.dart", "lib/features/build/build_page.dart",
		"android/app/src/main/AndroidManifest.xml", "android/gradlew", "scripts/run.sh", "packages/core/pubspec.yaml"}
	for _, m := range mustHave {
		if !contains(got, m) {
			t.Errorf("missing %s in %v", m, got)
		}
	}
	mustNot := []string{"build/app/out.apk", "android/build/x", "android/app/build/y", "packages/core/build/z",
		"android/local.properties", "ios/Flutter/Generated.xcconfig", "linux/flutter/ephemeral/.plugin_symlinks/x/y",
		".dart_tool/package_config.json", ".git/HEAD", "ios/Pods/Pod.swift"}
	for _, m := range mustNot {
		if contains(got, m) {
			t.Errorf("%s should have been ignored", m)
		}
	}

	for _, f := range res.Files {
		switch f.RelPath {
		case "android/gradlew", "scripts/run.sh":
			if !f.Exec {
				t.Errorf("%s should be executable", f.RelPath)
			}
		case "android/key.properties":
			if !f.Sensitive {
				t.Error("key.properties should be flagged sensitive")
			}
		}
	}
}

func TestReadContentNormalizesGradlewCRLF(t *testing.T) {
	root := t.TempDir()
	write(t, root, "android/gradlew", "#!/bin/sh\r\necho hi\r\n", 0644)
	write(t, root, "lib/a.dart", "a\r\nb\r\n", 0644)
	res, _ := CollectFiles(root, 0)
	for _, f := range res.Files {
		data, err := ReadContent(f)
		if err != nil {
			t.Fatal(err)
		}
		switch f.RelPath {
		case "android/gradlew":
			if string(data) != "#!/bin/sh\necho hi\n" {
				t.Errorf("gradlew not normalised: %q", data)
			}
		case "lib/a.dart":
			if string(data) != "a\r\nb\r\n" {
				t.Errorf("source files must be left alone: %q", data)
			}
		}
	}
}

func TestSymlinksAndLargeFilesSkipped(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	root := t.TempDir()
	write(t, root, "lib/a.dart", "a", 0644)
	write(t, root, "big.bin", "0123456789", 0644)
	if err := os.Symlink(filepath.Join(root, "lib"), filepath.Join(root, "linkdir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "lib/a.dart"), filepath.Join(root, "linkfile")); err != nil {
		t.Fatal(err)
	}
	res, err := CollectFiles(root, 5)
	if err != nil {
		t.Fatal(err)
	}
	got := names(res)
	if len(got) != 1 || got[0] != "lib/a.dart" {
		t.Errorf("got %v", got)
	}
	if len(res.Skipped) != 3 {
		t.Errorf("expected 3 skipped entries (2 symlinks + 1 too large), got %v", res.Skipped)
	}
}

func TestUnreadableDirDoesNotAbort(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permission test needs a non-root unix user")
	}
	root := t.TempDir()
	write(t, root, "lib/a.dart", "a", 0644)
	write(t, root, "secret/b.dart", "b", 0644)
	os.Chmod(filepath.Join(root, "secret"), 0)
	defer os.Chmod(filepath.Join(root, "secret"), 0755)
	res, err := CollectFiles(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(names(res), "lib/a.dart") {
		t.Error("readable files must still be collected")
	}
}
