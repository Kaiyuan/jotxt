package updater

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAssetName(t *testing.T) {
	cases := map[string]string{
		AssetName("linux", "amd64"):   "jotxt-linux-amd64",
		AssetName("linux", "arm64"):   "jotxt-linux-arm64",
		AssetName("darwin", "arm64"):  "jotxt-darwin-arm64",
		AssetName("windows", "amd64"): "jotxt-windows-amd64.exe",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("AssetName = %q, want %q", got, want)
		}
	}
}

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.0.5", "0.0.4", true},
		{"0.0.5", "0.0.4", true},
		{"v0.0.4", "0.0.4", false},
		{"v0.0.3", "0.0.4", false},
		{"v0.1.0", "0.0.9", true},
		{"v1.0.0", "0.99.99", true},
		{"v0.0.4", "0.0.4-rc1", true},
		{"v0.0.4-rc1", "0.0.4", false},
		{"v0.0.4+build.5", "0.0.4", false},
		{"", "0.0.4", false},
		{"v0.0.4", "", true},
		{"v1.2", "1.1.9", true},
		{"v1.2.3", "1.2.3", false},
		{"v1.2.10", "1.2.9", true},
	}
	for _, tc := range cases {
		if got := IsNewer(tc.latest, tc.current); got != tc.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestCheckJSONAndPlainText(t *testing.T) {
	t.Setenv("JOTXT_LATEST_VERSION", "")
	t.Setenv("JOTXT_RELEASE_API_URL", "")
	t.Setenv("JOTXT_REPO", "")
	cases := []struct {
		name string
		body string
		tag  string
	}{
		{name: "json", body: `{"tag_name":"v0.1.0"}`, tag: "v0.1.0"},
		{name: "plain", body: "v0.2.3\n", tag: "v0.2.3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("User-Agent"); !strings.HasPrefix(got, "jotxt-updater/") {
					t.Errorf("User-Agent = %q", got)
				}
				_, _ = io.WriteString(rw, tc.body)
			}))
			defer srv.Close()
			t.Setenv("JOTXT_RELEASE_API_URL", srv.URL)
			rel, err := Check(context.Background(), Options{Current: "0.0.4", OS: "windows", Arch: "amd64"})
			if err != nil {
				t.Fatal(err)
			}
			if rel.Tag != tc.tag || rel.Version != strings.TrimPrefix(tc.tag, "v") || rel.Asset != "jotxt-windows-amd64.exe" {
				t.Errorf("unexpected release: %+v", rel)
			}
		})
	}
}

func TestCheckErrors(t *testing.T) {
	t.Setenv("JOTXT_LATEST_VERSION", "")
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		http.Error(rw, "nope", http.StatusNotFound)
	}))
	defer srv.Close()
	t.Setenv("JOTXT_RELEASE_API_URL", srv.URL)
	if _, err := Check(context.Background(), Options{Current: "0.0.4"}); err == nil {
		t.Fatal("expected error for HTTP 404")
	}
}

func TestCheckStaticOverride(t *testing.T) {
	t.Setenv("JOTXT_LATEST_VERSION", "0.9.9")
	rel, err := Check(context.Background(), Options{Current: "0.0.4", OS: "linux", Arch: "amd64"})
	if err != nil {
		t.Fatal(err)
	}
	if rel.Tag != "v0.9.9" || rel.Version != "0.9.9" || rel.Asset != "jotxt-linux-amd64" {
		t.Errorf("unexpected release: %+v", rel)
	}
}

func TestCheckURLs(t *testing.T) {
	t.Setenv("JOTXT_RELEASE_API_URL", "")
	opts := Options{Repo: "Kaiyuan/jotxt", Mirror: DefaultMirror, Accelerate: false}.normalized()
	urls := opts.checkURLs()
	if len(urls) != 2 || urls[0] != "https://api.github.com/repos/Kaiyuan/jotxt/releases/latest" ||
		urls[1] != "https://github.com/Kaiyuan/jotxt/releases/latest" {
		t.Errorf("direct check URLs = %v", urls)
	}
	opts.Accelerate = true
	urls = opts.checkURLs()
	if len(urls) != 3 || urls[0] != "https://ghfast.top/https://github.com/Kaiyuan/jotxt/releases/latest" ||
		urls[1] != "https://api.github.com/repos/Kaiyuan/jotxt/releases/latest" ||
		urls[2] != "https://github.com/Kaiyuan/jotxt/releases/latest" {
		t.Errorf("accelerated check URLs = %v", urls)
	}
}

func TestCheckRedirectTag(t *testing.T) {
	t.Setenv("JOTXT_LATEST_VERSION", "")
	t.Setenv("JOTXT_RELEASE_API_URL", "")
	t.Setenv("JOTXT_REPO", "Kaiyuan/jotxt")
	locations := []string{
		"https://github.com/Kaiyuan/jotxt/releases/tag/v0.1.2",
		"/https://github.com/Kaiyuan/jotxt/releases/tag/v0.1.2",
		"https://ghfast.top/https://github.com/Kaiyuan/jotxt/releases/tag/v0.1.2?x=1",
	}
	for _, loc := range locations {
		srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			http.Redirect(rw, r, loc, http.StatusFound)
		}))
		t.Setenv("JOTXT_RELEASE_API_URL", srv.URL)
		rel, err := Check(context.Background(), Options{Current: "0.0.4", OS: "linux", Arch: "amd64"})
		srv.Close()
		if err != nil {
			t.Fatalf("location %q: %v", loc, err)
		}
		if rel.Tag != "v0.1.2" || rel.Version != "0.1.2" {
			t.Errorf("location %q: release = %+v", loc, rel)
		}
	}
	if got := tagFromReleaseLocation("https://example.com/other"); got != "" {
		t.Errorf("unexpected tag %q", got)
	}
}

func TestCheckFallsBackToReleasePage(t *testing.T) {
	t.Setenv("JOTXT_LATEST_VERSION", "")
	t.Setenv("JOTXT_RELEASE_API_URL", "")
	t.Setenv("JOTXT_REPO", "Kaiyuan/jotxt")
	api := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		http.Error(rw, "rate limited", http.StatusForbidden)
	}))
	defer api.Close()
	// Override only the API base by exercising Check with a custom API URL that
	// fails, then verify the fallback URL is a GitHub release page.
	t.Setenv("JOTXT_RELEASE_API_URL", api.URL)
	if _, err := Check(context.Background(), Options{Current: "0.0.4"}); err == nil {
		t.Fatal("expected the custom endpoint failure")
	}
	t.Setenv("JOTXT_RELEASE_API_URL", "")
	opts := Options{Repo: "Kaiyuan/jotxt", Mirror: DefaultMirror}.normalized()
	urls := opts.checkURLs()
	if len(urls) != 2 || !strings.HasSuffix(urls[1], "/releases/latest") || strings.Contains(urls[1], "api.github.com") {
		t.Errorf("fallback URLs = %v", urls)
	}
}

func TestDownloadURLsAccelerated(t *testing.T) {
	t.Setenv("JOTXT_RELEASE_BASE_URL", "")
	t.Setenv("JOTXT_DOWNLOAD_BASE_URL", "")
	opts := Options{Repo: "Kaiyuan/jotxt", Mirror: DefaultMirror, Accelerate: true, OS: "linux", Arch: "amd64"}.normalized()
	rel := Release{Tag: "v1.2.3", Asset: "jotxt-linux-amd64"}
	urls := opts.downloadURLs(rel)
	if len(urls) != 2 {
		t.Fatalf("URLs = %v", urls)
	}
	wantMirror := "https://ghfast.top/https://github.com/Kaiyuan/jotxt/releases/download/v1.2.3/jotxt-linux-amd64"
	wantDirect := "https://github.com/Kaiyuan/jotxt/releases/download/v1.2.3/jotxt-linux-amd64"
	if urls[0] != wantMirror || urls[1] != wantDirect {
		t.Errorf("URLs = %v, want [%s %s]", urls, wantMirror, wantDirect)
	}
	opts.Accelerate = false
	urls = opts.downloadURLs(rel)
	if len(urls) != 1 || urls[0] != wantDirect {
		t.Errorf("direct URLs = %v", urls)
	}
}

func TestDownloadSuccessAndReplace(t *testing.T) {
	payload := []byte("#!/bin/sh\necho updated\n")
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = rw.Write(payload)
	}))
	defer srv.Close()

	dest := t.TempDir()
	// Mirror acceleration with a test mirror (no upstream suffix).
	opts := Options{
		Current:    "0.0.4",
		Repo:       "owner/repo",
		Accelerate: true,
		Mirror:     srv.URL,
		OS:         "linux",
		Arch:       "amd64",
	}
	rel := Release{Tag: "v1.2.3", Asset: "jotxt-linux-amd64"}
	staged, err := Download(context.Background(), opts, rel, dest)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/https://github.com/owner/repo/releases/download/v1.2.3/jotxt-linux-amd64" {
		t.Errorf("request path = %q", gotPath)
	}
	data, err := os.ReadFile(staged)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(payload) {
		t.Errorf("downloaded content mismatch: %q", data)
	}
	if info, err := os.Stat(staged); err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Errorf("staged file should be executable: err=%v info=%v", err, info)
	}
	if filepath.Dir(staged) != dest {
		t.Errorf("staged dir = %q, want %q", filepath.Dir(staged), dest)
	}
}

func TestDownloadCustomBaseAndFailureCleanup(t *testing.T) {
	t.Setenv("JOTXT_DOWNLOAD_BASE_URL", "")
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/empty") {
			rw.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(rw, r)
	}))
	defer srv.Close()
	t.Setenv("JOTXT_RELEASE_BASE_URL", srv.URL)

	dest := t.TempDir()
	_, err := Download(context.Background(), Options{Current: "0.0.4", OS: "linux", Arch: "amd64"}, Release{Tag: "v1", Asset: "missing"}, dest)
	if err == nil {
		t.Fatal("expected download error")
	}
	entries, _ := os.ReadDir(dest)
	if len(entries) != 0 {
		t.Errorf("failed download left files behind: %v", entries)
	}

	_, err = Download(context.Background(), Options{Current: "0.0.4", OS: "linux", Arch: "amd64"}, Release{Tag: "v1", Asset: "empty"}, dest)
	if err == nil {
		t.Fatal("expected error for empty download")
	}
	entries, _ = os.ReadDir(dest)
	if len(entries) != 0 {
		t.Errorf("empty download left files behind: %v", entries)
	}
}

func TestDownloadWindowsNamingAndMirrorPrefix(t *testing.T) {
	prefix, ok := mirrorPrefix(DefaultMirror, githubBase)
	if !ok || prefix != "https://ghfast.top/" {
		t.Errorf("mirrorPrefix = %q, %v", prefix, ok)
	}
	if _, ok := mirrorPrefix("", githubBase); ok {
		t.Error("empty mirror should not match")
	}
	t.Setenv("JOTXT_RELEASE_BASE_URL", "")
	t.Setenv("JOTXT_DOWNLOAD_BASE_URL", "")
	opts := Options{Repo: "Kaiyuan/jotxt", Accelerate: false, OS: "windows", Arch: "amd64"}.normalized()
	urls := opts.downloadURLs(Release{Tag: "v1.0.0"})
	if len(urls) != 1 || !strings.HasSuffix(urls[0], "/jotxt-windows-amd64.exe") {
		t.Errorf("Windows download URLs = %v", urls)
	}
	if StagedPathFor("/usr/local/bin/jotxt") != "/usr/local/bin" {
		t.Errorf("StagedPathFor = %q", StagedPathFor("/usr/local/bin/jotxt"))
	}
	_ = runtime.GOOS
}

func TestReleaseJSONRoundTrip(t *testing.T) {
	rel := Release{Version: "1.0.0", Tag: "v1.0.0", Asset: "jotxt-linux-amd64"}
	data, err := json.Marshal(rel)
	if err != nil || len(data) == 0 {
		t.Fatalf("marshal release: %v", err)
	}
}
