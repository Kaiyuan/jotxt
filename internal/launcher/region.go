package launcher

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var regionProbeTimeout = 1500 * time.Millisecond

// DetectRegion decides whether the current network is in mainland China.
// JOTXT_REGION=CN|GLOBAL overrides automatic detection. The online lookup is
// best-effort and falls back to timezone/locale heuristics when offline.
func DetectRegion() string {
	if region := normalizeRegion(os.Getenv("JOTXT_REGION")); region != "" {
		return region
	}
	if region := detectRegionOnline(); region != "" {
		return region
	}
	return detectRegionLocal()
}

func detectRegionOnline() string {
	ctx, cancel := context.WithTimeout(context.Background(), regionProbeTimeout)
	defer cancel()
	if code := probeCountry(ctx, "https://ipinfo.io/country", "text"); code != "" {
		return regionFromCountry(code)
	}
	if code := probeCountry(ctx, "https://api.country.is/", "json"); code != "" {
		return regionFromCountry(code)
	}
	return ""
}

func probeCountry(ctx context.Context, endpoint, format string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "JOTXT-region-check")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil {
		return ""
	}
	if format == "json" {
		var payload struct {
			Country string `json:"country"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return ""
		}
		return strings.ToUpper(strings.TrimSpace(payload.Country))
	}
	return strings.ToUpper(strings.TrimSpace(string(body)))
}

func regionFromCountry(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return ""
	}
	if code == "CN" {
		return "CN"
	}
	// A valid response from a non-China country settles the detection.
	if len(code) == 2 {
		return "GLOBAL"
	}
	return ""
}

func detectRegionLocal() string {
	tz := strings.ToLower(strings.TrimSpace(os.Getenv("TZ")))
	if tz == "" {
		if local := time.Local; local != nil {
			tz = strings.ToLower(local.String())
		}
	}
	for _, marker := range []string{"asia/shanghai", "asia/chongqing", "asia/harbin", "asia/urumqi", "asia/kashgar", "china standard time", "prc"} {
		if strings.Contains(tz, marker) {
			return "CN"
		}
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
		if strings.HasPrefix(v, "zh_cn") || strings.HasPrefix(v, "zh-cn") || v == "zh_cn.utf-8" || strings.HasPrefix(v, "zh_hans") {
			return "CN"
		}
	}
	return "GLOBAL"
}
