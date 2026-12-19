package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// Preferences are account-level interface settings. They travel with the user
// so every browser and device opens the workspace with the same theme, palette,
// language, layout, text size, and motion preference.
type Preferences struct {
	Theme            string   `json:"theme"`
	Tone             string   `json:"tone"`
	Density          string   `json:"density"`
	Text             string   `json:"text"`
	EditorMode       string   `json:"editorMode"`
	ReduceMotion     bool     `json:"reduceMotion"`
	SidebarCollapsed bool     `json:"sidebarCollapsed"`
	Locale           string   `json:"locale"`
	ExpandedFolders  []string `json:"expandedFolders"`
	DailyPageID      string   `json:"dailyPageId"`
	MaxPanes         int      `json:"maxPanes"`
}

func DefaultPreferences() Preferences {
	return Preferences{
		Theme:           "system",
		Tone:            "warm",
		Density:         "comfortable",
		Text:            "default",
		EditorMode:      "rich",
		ExpandedFolders: []string{},
		MaxPanes:        2,
	}
}

// Normalize replaces values outside the supported sets with safe defaults so a
// crafted request cannot inject CSS or arbitrary data into the interface.
func (p *Preferences) Normalize() {
	switch p.Theme {
	case "light", "dark", "system":
	default:
		p.Theme = "system"
	}
	switch p.Tone {
	case "warm", "cool", "gray":
	default:
		p.Tone = "warm"
	}
	switch p.Density {
	case "comfortable", "wide":
	default:
		p.Density = "comfortable"
	}
	switch p.Text {
	case "default", "large":
	default:
		p.Text = "default"
	}
	switch p.EditorMode {
	case "rich", "plain":
	default:
		p.EditorMode = "rich"
	}
	switch p.Locale {
	case "", "en", "zh-CN", "zh-TW", "ja", "ko":
	default:
		p.Locale = ""
	}
	cleaned := make([]string, 0, len(p.ExpandedFolders))
	seen := make(map[string]bool, len(p.ExpandedFolders))
	for _, raw := range p.ExpandedFolders {
		key := strings.TrimSpace(raw)
		if key == "" || len(key) > 80 || seen[key] {
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, key)
		if len(cleaned) >= 200 {
			break
		}
	}
	p.ExpandedFolders = cleaned
	p.DailyPageID = strings.TrimSpace(p.DailyPageID)
	if len(p.DailyPageID) > 80 {
		p.DailyPageID = ""
	}
	if p.MaxPanes < 1 || p.MaxPanes > 4 {
		p.MaxPanes = 2
	}
}

func (s *Store) GetPreferences(userID string) (Preferences, bool, error) {
	var raw string
	err := s.db.QueryRow(`SELECT value FROM user_preferences WHERE user_id = ?`, userID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultPreferences(), false, nil
	}
	if err != nil {
		return DefaultPreferences(), false, err
	}
	var prefs Preferences
	if err := json.Unmarshal([]byte(raw), &prefs); err != nil {
		return DefaultPreferences(), true, nil
	}
	prefs.Normalize()
	return prefs, true, nil
}

func (s *Store) SavePreferences(userID string, prefs Preferences) (Preferences, error) {
	prefs.Normalize()
	if prefs.DailyPageID != "" {
		var count int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE id = ? AND owner_id = ? AND is_template = 0`,
			prefs.DailyPageID, userID).Scan(&count); err != nil {
			return prefs, err
		}
		if count == 0 {
			prefs.DailyPageID = ""
		}
	}
	encoded, err := json.Marshal(prefs)
	if err != nil {
		return prefs, err
	}
	ts := now()
	_, err = s.db.Exec(`INSERT INTO user_preferences (user_id, value, updated_at)
		VALUES (?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		userID, string(encoded), ts)
	return prefs, err
}
