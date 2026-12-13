package httpapi

import (
	"net/http"
	"testing"
)

func TestUserPreferencesHTTPFlow(t *testing.T) {
	admin, base := setupAPI(t)

	status, initial := admin.json(http.MethodGet, "/api/me/preferences", nil)
	if status != http.StatusOK || initial["configured"] != false {
		t.Fatalf("initial preferences: %d %v", status, initial)
	}
	prefs, _ := initial["preferences"].(map[string]any)
	if prefs["theme"] != "system" || prefs["tone"] != "warm" {
		t.Fatalf("unexpected defaults: %v", prefs)
	}

	wanted := map[string]any{
		"theme": "dark", "tone": "cool", "density": "wide", "text": "large",
		"reduceMotion": true, "sidebarCollapsed": true, "locale": "ja",
	}
	status, saved := admin.json(http.MethodPut, "/api/me/preferences", wanted)
	if status != http.StatusOK || saved["configured"] != true {
		t.Fatalf("save preferences: %d %v", status, saved)
	}
	got, _ := saved["preferences"].(map[string]any)
	for key, value := range wanted {
		if got[key] != value {
			t.Fatalf("saved %s = %v, want %v", key, got[key], value)
		}
	}

	status, fetched := admin.json(http.MethodGet, "/api/me/preferences", nil)
	if status != http.StatusOK || fetched["configured"] != true {
		t.Fatalf("fetch preferences: %d %v", status, fetched)
	}

	status, bootstrap := admin.json(http.MethodGet, "/api/bootstrap", nil)
	if status != http.StatusOK || bootstrap["preferencesConfigured"] != true {
		t.Fatalf("bootstrap preferences: %d %v", status, bootstrap)
	}
	bootPrefs, _ := bootstrap["preferences"].(map[string]any)
	if bootPrefs["tone"] != "cool" || bootPrefs["locale"] != "ja" {
		t.Fatalf("bootstrap did not include saved preferences: %v", bootPrefs)
	}

	status, me := admin.json(http.MethodGet, "/api/me", nil)
	if status != http.StatusOK {
		t.Fatalf("get me: %d %v", status, me)
	}
	mePrefs, _ := me["preferences"].(map[string]any)
	if mePrefs["theme"] != "dark" {
		t.Fatalf("me did not include preferences: %v", me)
	}

	bob := createUserAndLogin(t, admin, base, "prefsbob")
	status, bobInitial := bob.json(http.MethodGet, "/api/me/preferences", nil)
	if status != http.StatusOK || bobInitial["configured"] != false {
		t.Fatalf("bob initial preferences: %d %v", status, bobInitial)
	}
	status, _ = bob.json(http.MethodPut, "/api/me/preferences", map[string]any{
		"theme": "light", "tone": "gray", "density": "comfortable", "text": "default",
		"reduceMotion": false, "sidebarCollapsed": false, "locale": "ko",
	})
	if status != http.StatusOK {
		t.Fatalf("bob save preferences: %d", status)
	}
	status, bobFetched := bob.json(http.MethodGet, "/api/me/preferences", nil)
	if status != http.StatusOK {
		t.Fatalf("bob fetch preferences: %d %v", status, bobFetched)
	}
	bobPrefs, _ := bobFetched["preferences"].(map[string]any)
	if bobPrefs["tone"] != "gray" || bobPrefs["locale"] != "ko" {
		t.Fatalf("bob preferences not isolated: %v", bobPrefs)
	}

	// The admin's palette must not be affected by another account.
	status, adminAgain := admin.json(http.MethodGet, "/api/me/preferences", nil)
	if status != http.StatusOK {
		t.Fatalf("admin refetch: %d %v", status, adminAgain)
	}
	adminPrefs, _ := adminAgain["preferences"].(map[string]any)
	if adminPrefs["tone"] != "cool" || adminPrefs["locale"] != "ja" {
		t.Fatalf("admin preferences changed by another user: %v", adminPrefs)
	}

	// Unsupported values are normalised rather than stored verbatim.
	status, normalized := bob.json(http.MethodPut, "/api/me/preferences", map[string]any{
		"theme": "neon", "tone": "rainbow", "density": "tiny", "text": "huge",
		"reduceMotion": true, "sidebarCollapsed": true, "locale": "xx",
	})
	if status != http.StatusOK {
		t.Fatalf("normalise preferences: %d %v", status, normalized)
	}
	clean, _ := normalized["preferences"].(map[string]any)
	if clean["theme"] != "system" || clean["tone"] != "warm" || clean["density"] != "comfortable" ||
		clean["text"] != "default" || clean["locale"] != "" {
		t.Fatalf("invalid preferences were not normalised: %v", clean)
	}
	if clean["reduceMotion"] != true || clean["sidebarCollapsed"] != true {
		t.Fatalf("valid booleans were lost: %v", clean)
	}
}
