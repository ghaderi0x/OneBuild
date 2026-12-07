package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest, cur string
		want        bool
	}{
		{"v1.0.2", "1.0.1", true},
		{"v1.0.1", "1.0.1", false},
		{"v1.0.0", "1.0.1", false},
		{"v1.10.0", "1.9.9", true},
		{"v2.0", "1.9.9", true},
		{"v1.0.1", "1.0.1.0", false},
	}
	for _, c := range cases {
		if got := isNewer(c.latest, c.cur); got != c.want {
			t.Errorf("isNewer(%q,%q)=%v want %v", c.latest, c.cur, got, c.want)
		}
	}
}

func TestCheckForUpdateAndChecksum(t *testing.T) {
	bin := []byte("binary-data")
	sum := sha256.Sum256(bin)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rel":
			w.Write([]byte(`{"tag_name":"v9.9.9","assets":[{"name":"checksums.txt","browser_download_url":"` + srv.URL + `/sums"}]}`))
		case "/sums":
			w.Write([]byte(hex.EncodeToString(sum[:]) + "  onebuild-linux-amd64\n"))
		}
	}))
	defer srv.Close()
	old := releasesURL
	releasesURL = srv.URL + "/rel"
	defer func() { releasesURL = old }()

	latest, has := CheckForUpdate("1.0.1")
	if !has || latest != "v9.9.9" {
		t.Fatalf("got %q %v", latest, has)
	}
	rel, _ := fetchLatestRelease()
	if err := verifyChecksum(rel, "onebuild-linux-amd64", bin); err != nil {
		t.Errorf("valid checksum rejected: %v", err)
	}
	if err := verifyChecksum(rel, "onebuild-linux-amd64", []byte("tampered")); err == nil {
		t.Error("tampered binary accepted")
	}
}
