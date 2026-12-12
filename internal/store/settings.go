package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"jotxt/internal/secure"
)

type storedSiteSettings struct {
	SiteSettings
	SMTPPasswordEnc string `json:"smtpPasswordEnc,omitempty"`
	DefaultAIKeyEnc string `json:"defaultAiKeyEnc,omitempty"`
}

func (s *Store) GetSiteSettings() (SiteSettings, error) {
	settings := DefaultSiteSettings()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key='site'`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	var stored storedSiteSettings
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return settings, nil
	}
	settings = stored.SiteSettings
	if settings.SiteName == "" {
		settings.SiteName = "JOTXT"
	}
	if settings.DefaultAIQuota == 0 {
		settings.DefaultAIQuota = 100
	}
	if settings.SMTPPort == 0 {
		settings.SMTPPort = 587
	}
	if settings.SMTPTLS == "" {
		settings.SMTPTLS = "starttls"
	}
	if stored.SMTPPasswordEnc != "" {
		if plain, err := secure.Decrypt(s.key, stored.SMTPPasswordEnc); err == nil {
			settings.SMTPPassword = plain
			settings.SMTPPasswordSet = plain != ""
		}
	}
	if stored.DefaultAIKeyEnc != "" {
		if plain, err := secure.Decrypt(s.key, stored.DefaultAIKeyEnc); err == nil {
			settings.DefaultAIKey = plain
			settings.DefaultAIKeySet = plain != ""
		}
	}
	return settings, nil
}

func (s *Store) SaveSiteSettings(settings SiteSettings, smtpPassword, aiKey *string) error {
	stored := storedSiteSettings{SiteSettings: settings}
	stored.SMTPPassword = ""
	stored.SMTPPasswordSet = false
	stored.DefaultAIKey = ""
	stored.DefaultAIKeySet = false
	var raw string
	hasOld := s.db.QueryRow(`SELECT value FROM settings WHERE key='site'`).Scan(&raw) == nil
	var old storedSiteSettings
	if hasOld {
		_ = json.Unmarshal([]byte(raw), &old)
	}
	if smtpPassword != nil {
		if *smtpPassword == "" {
			stored.SMTPPasswordEnc = ""
		} else {
			enc, err := secure.Encrypt(s.key, *smtpPassword)
			if err != nil {
				return err
			}
			stored.SMTPPasswordEnc = enc
		}
	} else {
		stored.SMTPPasswordEnc = old.SMTPPasswordEnc
	}
	if aiKey != nil {
		if *aiKey == "" {
			stored.DefaultAIKeyEnc = ""
		} else {
			enc, err := secure.Encrypt(s.key, *aiKey)
			if err != nil {
				return err
			}
			stored.DefaultAIKeyEnc = enc
		}
	} else {
		stored.DefaultAIKeyEnc = old.DefaultAIKeyEnc
	}
	b, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings (key,value) VALUES ('site',?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, string(b))
	return err
}

func (s *Store) GetSetting(key string) string {
	var value string
	_ = s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&value)
	return value
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings (key,value) VALUES (?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

const pluginsDisabledSetting = "plugins_disabled"

// DisabledPlugins returns the set of plugin ids an administrator has turned off.
func (s *Store) DisabledPlugins() map[string]bool {
	out := map[string]bool{}
	raw := s.GetSetting(pluginsDisabledSetting)
	if strings.TrimSpace(raw) == "" {
		return out
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return out
	}
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			out[id] = true
		}
	}
	return out
}

// SetPluginEnabled records whether a discovered plugin is enabled. The default
// for a newly installed plugin is enabled; only disabled ids are stored.
func (s *Store) SetPluginEnabled(id string, enabled bool) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrNotFound
	}
	disabled := s.DisabledPlugins()
	if enabled {
		delete(disabled, id)
	} else {
		disabled[id] = true
	}
	ids := make([]string, 0, len(disabled))
	for item := range disabled {
		ids = append(ids, item)
	}
	sort.Strings(ids)
	b, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	return s.SetSetting(pluginsDisabledSetting, string(b))
}
