// Package updater checks GitHub Releases, downloads the platform binary, and
// stages it for replacement.
package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultRepo   = "Kaiyuan/jotxt"
	DefaultMirror = "https://ghfast.top/https://github.com"
	githubBase    = "https://github.com"
	githubAPIBase = "https://api.github.com"
)

// Options controls release lookup and download.
type Options struct {
	Current    string
	Repo       string
	Accelerate bool
	Mirror     string
	OS         string
	Arch       string
}

// Release describes the newest available release.
type Release struct {
	Version string
	Tag     string
	Asset   string
}

func (o Options) normalized() Options {
	if strings.TrimSpace(o.Repo) == "" {
		if env := strings.TrimSpace(os.Getenv("JOTXT_REPO")); env != "" {
			o.Repo = env
		} else {
			o.Repo = DefaultRepo
		}
	}
	o.Repo = strings.Trim(o.Repo, "/")
	if o.Mirror == "" {
		o.Mirror = DefaultMirror
	}
	o.Mirror = strings.TrimRight(strings.TrimSpace(o.Mirror), "/")
	if o.OS == "" {
		o.OS = runtime.GOOS
	}
	if o.Arch == "" {
		o.Arch = runtime.GOARCH
	}
	return o
}

// AssetName returns the release asset name for an OS and architecture.
func AssetName(goos, goarch string) string {
	name := fmt.Sprintf("jotxt-%s-%s", goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

func (o Options) assetName() string { return AssetName(o.OS, o.Arch) }

// TrimVersion removes a single leading v from a release tag.
func TrimVersion(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

// IsNewer reports whether latest is a newer semantic version than current.
func IsNewer(latest, current string) bool {
	a, okA := parseVersion(latest)
	b, okB := parseVersion(current)
	if !okA || !okB {
		return TrimVersion(latest) != "" && TrimVersion(latest) != TrimVersion(current)
	}
	for i := 0; i < 3; i++ {
		if a.nums[i] != b.nums[i] {
			return a.nums[i] > b.nums[i]
		}
	}
	if a.pre == b.pre {
		return false
	}
	if a.pre == "" {
		return true
	}
	if b.pre == "" {
		return false
	}
	return a.pre > b.pre
}

type version struct {
	nums [3]int
	pre  string
	raw  string
}

func parseVersion(input string) (version, bool) {
	v := TrimVersion(input)
	if v == "" {
		return version{}, false
	}
	if strings.HasPrefix(v, "V") {
		v = v[1:]
	}
	// Drop build metadata, keep an optional prerelease suffix.
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		pre = v[idx+1:]
		v = v[:idx]
	}
	if v == "" {
		return version{}, false
	}
	parts := strings.Split(v, ".")
	if len(parts) > 3 {
		return version{}, false
	}
	var out version
	out.pre = pre
	out.raw = input
	for i, part := range parts {
		if part == "" {
			return version{}, false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return version{}, false
		}
		out.nums[i] = n
	}
	return out, true
}

// Check looks up the latest release tag.
func Check(ctx context.Context, opts Options) (Release, error) {
	opts = opts.normalized()
	if tag, ok := staticLatestFromEnv(); ok {
		return makeRelease(opts, tag), nil
	}
	urls := opts.checkURLs()
	client := &http.Client{
		// Release pages such as /releases/latest redirect to /releases/tag/<tag>.
		// Stop at the redirect so the tag can be read from Location without
		// downloading the page itself.
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	var lastErr error
	for _, endpoint := range urls {
		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "jotxt-updater/"+opts.Current)
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err := client.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			loc := resp.Header.Get("Location")
			resp.Body.Close()
			cancel()
			if tag := tagFromReleaseLocation(loc); tag != "" {
				return makeRelease(opts, tag), nil
			}
			lastErr = fmt.Errorf("release lookup redirected without a tag")
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		resp.Body.Close()
		cancel()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("release lookup returned HTTP %d", resp.StatusCode)
			continue
		}
		var payload struct {
			TagName string `json:"tag_name"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			// A plain-text version response is convenient for private mirrors.
			v := strings.TrimSpace(string(body))
			if v != "" && !strings.ContainsAny(v, "{}<> \n\t\r") {
				payload.TagName = v
			} else {
				lastErr = fmt.Errorf("decode release info: %w", err)
				continue
			}
		}
		tag := strings.TrimSpace(payload.TagName)
		if tag == "" {
			tag = strings.TrimSpace(payload.Version)
		}
		if tag == "" {
			lastErr = errors.New("release response did not include a tag")
			continue
		}
		return makeRelease(opts, tag), nil
	}
	if lastErr == nil {
		lastErr = errors.New("no release endpoint configured")
	}
	return Release{}, lastErr
}

func staticLatestFromEnv() (string, bool) {
	v := strings.TrimSpace(os.Getenv("JOTXT_LATEST_VERSION"))
	if v == "" {
		return "", false
	}
	if !strings.HasPrefix(v, "v") && !strings.HasPrefix(v, "V") {
		v = "v" + v
	}
	return v, true
}

func makeRelease(opts Options, tag string) Release {
	if !strings.HasPrefix(tag, "v") && !strings.HasPrefix(tag, "V") {
		tag = "v" + tag
	}
	return Release{Version: TrimVersion(tag), Tag: tag, Asset: opts.assetName()}
}

// tagFromReleaseLocation extracts the tag from a GitHub release redirect
// Location such as https://github.com/owner/repo/releases/tag/v1.2.3 or the
// mirror-rewritten /https://github.com/owner/repo/releases/tag/v1.2.3.
func tagFromReleaseLocation(location string) string {
	location = strings.TrimSpace(location)
	const marker = "/releases/tag/"
	idx := strings.Index(location, marker)
	if idx < 0 {
		return ""
	}
	tag := location[idx+len(marker):]
	if cut := strings.IndexAny(tag, "/?#"); cut >= 0 {
		tag = tag[:cut]
	}
	return strings.TrimSpace(tag)
}

func (o Options) checkURLs() []string {
	if custom := strings.TrimSpace(os.Getenv("JOTXT_RELEASE_API_URL")); custom != "" {
		return []string{custom}
	}
	api := githubAPIBase + "/repos/" + o.Repo + "/releases/latest"
	page := githubBase + "/" + o.Repo + "/releases/latest"
	if o.Accelerate && o.Mirror != "" {
		if prefix, ok := mirrorPrefix(o.Mirror, githubBase); ok {
			// The mirror proxies github.com pages, not api.github.com.
			return []string{prefix + page, api, page}
		}
	}
	return []string{api, page}
}

func (o Options) downloadURLs(release Release) []string {
	asset := release.Asset
	if asset == "" {
		asset = o.assetName()
	}
	if base := strings.TrimRight(strings.TrimSpace(os.Getenv("JOTXT_RELEASE_BASE_URL")), "/"); base != "" {
		return []string{base + "/" + asset}
	}
	if base := strings.TrimRight(strings.TrimSpace(os.Getenv("JOTXT_DOWNLOAD_BASE_URL")), "/"); base != "" {
		return []string{base + "/" + asset}
	}
	path := "/" + o.Repo + "/releases/download/" + release.Tag + "/" + asset
	direct := githubBase + path
	if o.Accelerate && o.Mirror != "" {
		if prefix, ok := mirrorPrefix(o.Mirror, githubBase); ok {
			return []string{prefix + githubBase + path, direct}
		}
		return []string{o.Mirror + path, direct}
	}
	return []string{direct}
}

func mirrorPrefix(mirror, upstream string) (string, bool) {
	mirror = strings.TrimRight(strings.TrimSpace(mirror), "/")
	if mirror == "" {
		return "", false
	}
	if strings.HasSuffix(mirror, upstream) {
		return strings.TrimRight(strings.TrimSuffix(mirror, upstream), "/") + "/", true
	}
	return strings.TrimRight(mirror, "/") + "/", true
}

// Download fetches the release asset into destDir and returns the staged path.
func Download(ctx context.Context, opts Options, release Release, destDir string) (string, error) {
	opts = opts.normalized()
	if destDir == "" {
		destDir = os.TempDir()
	}
	pattern := ".jotxt-update-*"
	if opts.OS == "windows" {
		pattern += ".exe"
	}
	urls := opts.downloadURLs(release)
	var lastErr error
	for _, assetURL := range urls {
		tmp, err := os.CreateTemp(destDir, pattern)
		if err != nil {
			return "", err
		}
		tmpPath := tmp.Name()
		ok := false
		defer func() {
			if !ok {
				_ = os.Remove(tmpPath)
			}
		}()
		reqCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, assetURL, nil)
		if err != nil {
			cancel()
			tmp.Close()
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "jotxt-updater/"+opts.Current)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			tmp.Close()
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			cancel()
			tmp.Close()
			lastErr = fmt.Errorf("download returned HTTP %d", resp.StatusCode)
			continue
		}
		n, copyErr := io.Copy(tmp, resp.Body)
		resp.Body.Close()
		cancel()
		if closeErr := tmp.Close(); closeErr != nil && copyErr == nil {
			copyErr = closeErr
		}
		if copyErr != nil {
			lastErr = copyErr
			continue
		}
		if n == 0 {
			lastErr = errors.New("downloaded file is empty")
			continue
		}
		if resp.ContentLength > 0 && n != resp.ContentLength {
			lastErr = fmt.Errorf("download truncated: got %d of %d bytes", n, resp.ContentLength)
			continue
		}
		if opts.OS != "windows" {
			if err := os.Chmod(tmpPath, 0o755); err != nil {
				lastErr = err
				continue
			}
		}
		ok = true
		return tmpPath, nil
	}
	if lastErr == nil {
		lastErr = errors.New("download failed")
	}
	return "", lastErr
}

// StagedPathFor returns the directory to place a staged update beside the
// executing binary so replacement stays on the same filesystem.
func StagedPathFor(exe string) string {
	dir := filepath.Dir(exe)
	if dir == "" || dir == "." {
		return "."
	}
	return dir
}
