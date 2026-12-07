package ghapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"onebuild/internal/fsutil"
)

func TestUploadFilesAPI(t *testing.T) {
	var mu sync.Mutex
	var blobs int32
	var trees []createTreeRequest
	flaky := int32(0)

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/git/ref/heads/main", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PATCH" {
			w.Write([]byte(`{}`))
			return
		}
		w.Write([]byte(`{"object":{"sha":"basecommit"}}`))
	})
	mux.HandleFunc("/repos/o/r/git/refs/heads/main", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) })
	mux.HandleFunc("/repos/o/r/git/commits/basecommit", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"sha":"basecommit","tree":{"sha":"basetree"}}`))
	})
	mux.HandleFunc("/repos/o/r/git/blobs", func(w http.ResponseWriter, r *http.Request) {
		// first blob request fails with 502 to exercise retry
		if atomic.AddInt32(&flaky, 1) == 1 {
			http.Error(w, `{"message":"bad gateway"}`, 502)
			return
		}
		atomic.AddInt32(&blobs, 1)
		w.Write([]byte(`{"sha":"blobsha"}`))
	})
	mux.HandleFunc("/repos/o/r/git/trees", func(w http.ResponseWriter, r *http.Request) {
		var req createTreeRequest
		json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		trees = append(trees, req)
		n := len(trees)
		mu.Unlock()
		w.Write([]byte(`{"sha":"tree` + string(rune('0'+n)) + `"}`))
	})
	mux.HandleFunc("/repos/o/r/git/commits", func(w http.ResponseWriter, r *http.Request) {
		var req createCommitRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Parents[0] != "basecommit" || !strings.HasPrefix(req.Tree, "tree") {
			t.Errorf("bad commit request %+v", req)
		}
		w.Write([]byte(`{"sha":"newcommit"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	old := apiBase
	apiBase = srv.URL
	defer func() { apiBase = old }()

	c := NewClient("tok")
	files := []UploadFile{
		{Entry: fsutil.FileEntry{RelPath: "lib/main.dart"}, Content: []byte("void main(){}")},
		{Entry: fsutil.FileEntry{RelPath: "android/gradlew", Exec: true}, Content: []byte("#!/bin/sh\n")},
		{Entry: fsutil.FileEntry{RelPath: "assets/logo.png"}, Content: []byte{0x89, 'P', 'N', 'G', 0, 1, 2}},
		{Entry: fsutil.FileEntry{RelPath: "empty.txt"}, Content: []byte{}},
	}
	sha, err := c.UploadFilesAPI("o", "r", "main", files, "msg", nil)
	if err != nil {
		t.Fatal(err)
	}
	if sha != "newcommit" {
		t.Errorf("sha = %q", sha)
	}
	if blobs != 2 { // png + empty file
		t.Errorf("expected 2 blob uploads, got %d", blobs)
	}
	var inline, exec int
	for _, tr := range trees {
		for _, e := range tr.Tree {
			if e.Content != nil {
				inline++
			}
			if e.Mode == "100755" {
				exec++
			}
		}
	}
	if inline != 2 || exec != 1 {
		t.Errorf("inline=%d exec=%d", inline, exec)
	}
}

func TestDispatchRetriesUntilRegistered(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 2 {
			http.Error(w, `{"message":"Not Found"}`, 404)
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	old := apiBase
	apiBase = srv.URL
	defer func() { apiBase = old }()
	if err := NewClient("t").DispatchWorkflow("o", "r", "onebuild.yml", "main", 30e9); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("calls = %d", calls)
	}
}

func TestMissingScopes(t *testing.T) {
	c := &Client{Scopes: "repo, gist"}
	if m := c.MissingScopes("repo", "workflow"); len(m) != 1 || m[0] != "workflow" {
		t.Errorf("%v", m)
	}
	if (&Client{}).MissingScopes("repo") != nil {
		t.Error("fine-grained tokens report no scopes")
	}
}

func TestSafeZipName(t *testing.T) {
	for _, bad := range []string{"../x", "a/../../x", "/etc/passwd", "C:evil", "..", `..\x`} {
		if _, ok := safeZipName(bad); ok {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if n, ok := safeZipName("dir/file.apk"); !ok || n != "dir/file.apk" {
		t.Error("normal name rejected")
	}
}
