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
	if prefs["theme"] != "system" || prefs["tone"] != "warm" || prefs["editorMode"] != "rich" || prefs["maxPanes"] != float64(2) {
		t.Fatalf("unexpected defaults: %v", prefs)
	}

	wanted := map[string]any{
		"theme": "dark", "tone": "cool", "density": "wide", "text": "large", "editorMode": "plain",
		"reduceMotion": true, "sidebarCollapsed": true, "locale": "ja",
		"maxPanes": float64(3),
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
		"theme": "neon", "tone": "rainbow", "density": "tiny", "text": "huge", "editorMode": "rendered",
		"reduceMotion": true, "sidebarCollapsed": true, "locale": "xx",
		"maxPanes": 9,
	})
	if status != http.StatusOK {
		t.Fatalf("normalise preferences: %d %v", status, normalized)
	}
	clean, _ := normalized["preferences"].(map[string]any)
	if clean["theme"] != "system" || clean["tone"] != "warm" || clean["density"] != "comfortable" ||
		clean["text"] != "default" || clean["editorMode"] != "rich" || clean["locale"] != "" || clean["maxPanes"] != float64(2) {
		t.Fatalf("invalid preferences were not normalised: %v", clean)
	}
	if clean["reduceMotion"] != true || clean["sidebarCollapsed"] != true {
		t.Fatalf("valid booleans were lost: %v", clean)
	}
}

func TestPreferencesSidebarFoldersAndDailyPage(t *testing.T) {
	admin, base := setupAPI(t)
	status, page := admin.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "Chosen daily note",
	})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	pageID, _ := page["id"].(string)

	wanted := map[string]any{
		"theme": "light", "tone": "warm", "density": "comfortable", "text": "default",
		"reduceMotion": false, "sidebarCollapsed": false, "locale": "en",
		"expandedFolders": []string{"__unfiled", "fold_demo", "__unfiled", " "},
		"dailyPageId":     pageID,
	}
	status, saved := admin.json(http.MethodPut, "/api/me/preferences", wanted)
	if status != http.StatusOK {
		t.Fatalf("save preferences: %d %v", status, saved)
	}
	got, _ := saved["preferences"].(map[string]any)
	if got["dailyPageId"] != pageID {
		t.Fatalf("dailyPageId = %v, want %s", got["dailyPageId"], pageID)
	}
	folders, _ := got["expandedFolders"].([]any)
	if len(folders) != 2 || folders[0] != "__unfiled" || folders[1] != "fold_demo" {
		t.Fatalf("expandedFolders = %v", got["expandedFolders"])
	}

	status, fetched := admin.json(http.MethodGet, "/api/me/preferences", nil)
	if status != http.StatusOK {
		t.Fatalf("fetch preferences: %d %v", status, fetched)
	}
	fetchedPrefs, _ := fetched["preferences"].(map[string]any)
	if fetchedPrefs["dailyPageId"] != pageID {
		t.Fatalf("fetched dailyPageId = %v", fetchedPrefs["dailyPageId"])
	}

	// Unknown or another user's page ids are discarded rather than stored.
	bob := createUserAndLogin(t, admin, base, "prefsdailybob")
	status, bobSaved := bob.json(http.MethodPut, "/api/me/preferences", map[string]any{
		"expandedFolders": []string{"__unfiled"},
		"dailyPageId":     pageID,
	})
	if status != http.StatusOK {
		t.Fatalf("bob save preferences: %d %v", status, bobSaved)
	}
	bobPrefs, _ := bobSaved["preferences"].(map[string]any)
	if bobPrefs["dailyPageId"] != "" {
		t.Fatalf("foreign dailyPageId was kept: %v", bobPrefs["dailyPageId"])
	}
	status, bobSaved = bob.json(http.MethodPut, "/api/me/preferences", map[string]any{
		"expandedFolders": []string{"__unfiled"},
		"dailyPageId":     "pg_missing",
	})
	if status != http.StatusOK {
		t.Fatalf("bob save invalid daily page: %d %v", status, bobSaved)
	}
	bobPrefs, _ = bobSaved["preferences"].(map[string]any)
	if bobPrefs["dailyPageId"] != "" {
		t.Fatalf("missing dailyPageId was kept: %v", bobPrefs["dailyPageId"])
	}
}
