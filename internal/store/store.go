package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"jotxt/internal/secure"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrFolderNotFound = errors.New("folder not found")
	ErrConflict       = errors.New("conflict")
	ErrForbidden      = errors.New("forbidden")
	ErrQuota          = errors.New("quota exceeded")
	ErrDisabled       = errors.New("account disabled")
)

type Page struct {
	ID         string     `json:"id"`
	OwnerID    string     `json:"ownerId,omitempty"`
	Title      string     `json:"title"`
	Icon       string     `json:"icon"`
	Cover      string     `json:"cover"`
	Tags       []string   `json:"tags"`
	ParentID   string     `json:"parentId,omitempty"`
	FolderID   string     `json:"folderId,omitempty"`
	Position   float64    `json:"position"`
	Pinned     bool       `json:"pinned"`
	IsTemplate bool       `json:"isTemplate"`
	IsPublic   bool       `json:"isPublic"`
	PublicSlug string     `json:"publicSlug,omitempty"`
	Preview    string     `json:"preview,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	TrashedAt  *time.Time `json:"trashedAt,omitempty"`
}

type Block struct {
	ID        string         `json:"id"`
	PageID    string         `json:"pageId,omitempty"`
	Type      string         `json:"type"`
	Text      string         `json:"text"`
	Checked   bool           `json:"checked"`
	Props     map[string]any `json:"props"`
	Position  float64        `json:"position"`
	CreatedAt time.Time      `json:"createdAt,omitempty"`
	UpdatedAt time.Time      `json:"updatedAt,omitempty"`
}

type PageDetail struct {
	Page
	Blocks []Block `json:"blocks"`
}

type PagePatch struct {
	Title      *string   `json:"title"`
	Icon       *string   `json:"icon"`
	Cover      *string   `json:"cover"`
	Tags       *[]string `json:"tags"`
	FolderID   *string   `json:"folderId"`
	Pinned     *bool     `json:"pinned"`
	Trashed    *bool     `json:"trashed"`
	IsTemplate *bool     `json:"isTemplate"`
	IsPublic   *bool     `json:"isPublic"`
	PublicSlug *string   `json:"publicSlug"`
}

type SearchResult struct {
	Page    Page   `json:"page"`
	Snippet string `json:"snippet"`
	Match   string `json:"match"`
}

type Meta struct {
	Version   string `json:"version"`
	Node      string `json:"node"`
	Engine    string `json:"engine"`
	Database  string `json:"database"`
	Started   string `json:"started"`
	PageCount int    `json:"pageCount"`
	WordCount int    `json:"wordCount"`
}

type User struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	Role         string     `json:"role"`
	Status       string     `json:"status"`
	AIProvider   string     `json:"aiProvider"`
	AIBaseURL    string     `json:"aiBaseUrl"`
	AIModel      string     `json:"aiModel"`
	AIKeySet     bool       `json:"aiKeySet"`
	AIEnabled    bool       `json:"aiEnabled"`
	AIQuota      int        `json:"aiQuota"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	LastLoginAt  *time.Time `json:"lastLoginAt,omitempty"`
	passwordHash string
	aiKeyEnc     string
}

func (u *User) IsAdmin() bool { return u != nil && u.Role == "admin" }

type PublicUser struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
}

type APIKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

type Invite struct {
	ID        string     `json:"id"`
	Email     string     `json:"email,omitempty"`
	Role      string     `json:"role"`
	CreatedBy string     `json:"createdBy,omitempty"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	UsedAt    *time.Time `json:"usedAt,omitempty"`
	UsedBy    string     `json:"usedBy,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

type AuditEntry struct {
	ID        string    `json:"id"`
	ActorID   string    `json:"actorId,omitempty"`
	ActorName string    `json:"actorName"`
	Action    string    `json:"action"`
	Target    string    `json:"target,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	IP        string    `json:"ip,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type SiteSettings struct {
	SiteName            string `json:"siteName"`
	RegistrationEnabled bool   `json:"registrationEnabled"`
	InviteRequired      bool   `json:"inviteRequired"`
	PublicPagesEnabled  bool   `json:"publicPagesEnabled"`
	DefaultAIQuota      int    `json:"defaultAiQuota"`
	DefaultAIProvider   string `json:"defaultAiProvider"`
	DefaultAIBaseURL    string `json:"defaultAiBaseUrl"`
	DefaultAIModel      string `json:"defaultAiModel"`
	DefaultAIKey        string `json:"-"`
	DefaultAIKeySet     bool   `json:"defaultAiKeySet"`
	AIAllowPrivate      bool   `json:"aiAllowPrivate"`
	SMTPEnabled         bool   `json:"smtpEnabled"`
	SMTPHost            string `json:"smtpHost"`
	SMTPPort            int    `json:"smtpPort"`
	SMTPUsername        string `json:"smtpUsername"`
	SMTPPassword        string `json:"-"`
	SMTPPasswordSet     bool   `json:"smtpPasswordSet"`
	SMTPFrom            string `json:"smtpFrom"`
	SMTPTLS             string `json:"smtpTls"`
}

func DefaultSiteSettings() SiteSettings {
	return SiteSettings{
		SiteName:            "JOTXT",
		RegistrationEnabled: false,
		InviteRequired:      true,
		PublicPagesEnabled:  true,
		DefaultAIQuota:      100,
		DefaultAIProvider:   "openai",
		DefaultAIBaseURL:    "https://api.openai.com/v1",
		DefaultAIModel:      "gpt-4o-mini",
		SMTPPort:            587,
		SMTPTLS:             "starttls",
	}
}

type AIUsage struct {
	Requests   int `json:"requests"`
	PromptChar int `json:"promptChars"`
	ReplyChar  int `json:"replyChars"`
}

type AdminStats struct {
	Users        int    `json:"users"`
	Admins       int    `json:"admins"`
	Pages        int    `json:"pages"`
	PublicPages  int    `json:"publicPages"`
	Blocks       int    `json:"blocks"`
	Trash        int    `json:"trash"`
	AIRequests   int    `json:"aiRequests"`
	DatabaseSize int64  `json:"databaseSize"`
	FilesSize    int64  `json:"filesSize"`
	Version      string `json:"version"`
}

type Store struct {
	db        *sql.DB
	path      string
	started   time.Time
	key       []byte
	dummyHash string
}

func Open(path string, key []byte) (*Store, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create data dir: %w", err)
		}
	}
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, path: path, started: time.Now(), key: key}
	s.dummyHash, _ = secure.HashPassword("not-a-real-password-for-timing")
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.seed(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Path() string { return s.path }

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS users (
	id            TEXT PRIMARY KEY,
	username      TEXT NOT NULL UNIQUE COLLATE NOCASE,
	email         TEXT NOT NULL UNIQUE COLLATE NOCASE,
	password_hash TEXT NOT NULL,
	role          TEXT NOT NULL DEFAULT 'user',
	status        TEXT NOT NULL DEFAULT 'active',
	ai_provider   TEXT NOT NULL DEFAULT '',
	ai_base_url   TEXT NOT NULL DEFAULT '',
	ai_model      TEXT NOT NULL DEFAULT '',
	ai_key_enc    TEXT NOT NULL DEFAULT '',
	ai_enabled    INTEGER NOT NULL DEFAULT 1,
	ai_quota      INTEGER NOT NULL DEFAULT -1,
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL,
	last_login_at TEXT
);
CREATE TABLE IF NOT EXISTS sessions (
	id           TEXT PRIMARY KEY,
	user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at   TEXT NOT NULL,
	expires_at   TEXT NOT NULL,
	last_seen_at TEXT NOT NULL,
	ip           TEXT NOT NULL DEFAULT '',
	user_agent   TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expiry ON sessions(expires_at);
CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS invites (
	id         TEXT PRIMARY KEY,
	code_hash  TEXT NOT NULL UNIQUE,
	email      TEXT NOT NULL DEFAULT '',
	role       TEXT NOT NULL DEFAULT 'user',
	created_by TEXT,
	expires_at TEXT,
	used_at    TEXT,
	used_by    TEXT,
	created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS api_keys (
	id           TEXT PRIMARY KEY,
	user_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name         TEXT NOT NULL,
	key_hash     TEXT NOT NULL UNIQUE,
	key_prefix   TEXT NOT NULL,
	created_at   TEXT NOT NULL,
	last_used_at TEXT,
	revoked_at   TEXT
);
CREATE INDEX IF NOT EXISTS idx_api_keys_user ON api_keys(user_id);
CREATE TABLE IF NOT EXISTS audit_log (
	id         TEXT PRIMARY KEY,
	actor_id   TEXT,
	actor_name TEXT NOT NULL DEFAULT '',
	action     TEXT NOT NULL,
	target     TEXT NOT NULL DEFAULT '',
	detail     TEXT NOT NULL DEFAULT '',
	ip         TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at DESC);
CREATE TABLE IF NOT EXISTS ai_usage (
	id               TEXT PRIMARY KEY,
	user_id          TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	provider         TEXT NOT NULL,
	model            TEXT NOT NULL,
	prompt_chars     INTEGER NOT NULL DEFAULT 0,
	completion_chars INTEGER NOT NULL DEFAULT 0,
	created_at       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ai_usage_user ON ai_usage(user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ai_usage_created ON ai_usage(created_at);
CREATE TABLE IF NOT EXISTS pages (
	id          TEXT PRIMARY KEY,
	title       TEXT NOT NULL DEFAULT '',
	icon        TEXT NOT NULL DEFAULT '',
	cover       TEXT NOT NULL DEFAULT '',
	tags        TEXT NOT NULL DEFAULT '[]',
	parent_id   TEXT,
	folder_id   TEXT,
	position    REAL NOT NULL DEFAULT 0,
	pinned      INTEGER NOT NULL DEFAULT 0,
	is_template INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	trashed_at  TEXT
);
CREATE TABLE IF NOT EXISTS folders (
	id         TEXT PRIMARY KEY,
	owner_id   TEXT NOT NULL,
	name       TEXT NOT NULL,
	position   REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_folders_owner ON folders(owner_id, position);
CREATE TABLE IF NOT EXISTS blocks (
	id         TEXT PRIMARY KEY,
	page_id    TEXT NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
	type       TEXT NOT NULL DEFAULT 'text',
	text       TEXT NOT NULL DEFAULT '',
	checked    INTEGER NOT NULL DEFAULT 0,
	props      TEXT NOT NULL DEFAULT '{}',
	position   REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_blocks_page ON blocks(page_id, position);
CREATE INDEX IF NOT EXISTS idx_pages_trash ON pages(trashed_at);
CREATE INDEX IF NOT EXISTS idx_pages_template ON pages(is_template);
`)
	if err != nil {
		return err
	}
	// Columns added after the original single-user schema.
	for _, col := range []struct {
		name string
		def  string
	}{
		{"owner_id", "TEXT"},
		{"folder_id", "TEXT"},
		{"is_public", "INTEGER NOT NULL DEFAULT 0"},
		{"public_slug", "TEXT"},
	} {
		if err := s.ensureColumn("pages", col.name, col.def); err != nil {
			return err
		}
	}
	_, err = s.db.Exec(`
CREATE INDEX IF NOT EXISTS idx_pages_owner ON pages(owner_id, trashed_at, is_template);
CREATE INDEX IF NOT EXISTS idx_pages_folder ON pages(owner_id, folder_id);
CREATE INDEX IF NOT EXISTS idx_pages_public ON pages(is_public, public_slug);
CREATE UNIQUE INDEX IF NOT EXISTS idx_pages_owner_slug ON pages(owner_id, public_slug) WHERE public_slug IS NOT NULL AND public_slug != '';
`)
	return err
}

func (s *Store) ensureColumn(table, column, definition string) error {
	rows, err := s.db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return err
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	if found {
		return nil
	}
	_, err = s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition))
	return err
}

func newID(prefix string) string {
	token, err := secure.RandomToken(12)
	if err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + token
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func parseTime(v string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, v)
	return t
}

func nullString(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func normTags(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	out := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(strings.TrimPrefix(tag, "#"))
		if len(tag) > 50 {
			tag = tag[:50]
		}
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
		if len(out) >= 30 {
			break
		}
	}
	return out
}

func clip(value string, max int) string {
	value = strings.TrimSpace(value)
	if max > 0 && len(value) > max {
		return value[:max]
	}
	return value
}

func safeCover(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "/assets/") || strings.HasPrefix(value, "/media/") {
		return value
	}
	return ""
}

func (s *Store) seed() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM pages`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	t := time.Now().UTC()
	day := func(n int) time.Time { return t.AddDate(0, 0, -n) }

	type seedBlock struct {
		typ     string
		text    string
		checked bool
		props   map[string]any
	}
	type seedPage struct {
		id, title, icon, cover string
		tags                   []string
		pinned                 bool
		template               bool
		updated                time.Time
		blocks                 []seedBlock
	}
	seeds := []seedPage{
		{
			id: "pg_daily_jots", title: "Daily Jots", icon: "📅", cover: "",
			tags: []string{"daily", "ideas"}, pinned: true, updated: t,
			blocks: []seedBlock{
				{typ: "callout", text: "Refactoring Notion-style block architecture for local-first setup. Quick capture speed is the highest priority.", props: map[string]any{"icon": "⚡", "title": "Morning Brain Dump"}},
				{typ: "todo", text: "Set up local-first SQLite WAL sync", checked: true},
				{typ: "todo", text: "Support global quick capture (⌘J)", checked: true},
				{typ: "todo", text: "Implement Docker Compose production image"},
				{typ: "todo", text: "Polish mobile touch targets and drag handles"},
				{typ: "bullet", text: "Zero-latency keyboard navigation via / commands"},
				{typ: "bullet", text: "Markdown-first export and import compatibility"},
				{typ: "quote", text: "The best note is the one you actually write down."},
				{typ: "heading2", text: "Open questions"},
				{typ: "text", text: "Should quick jots land in today’s daily page by default, or stay in an inbox until I sort them?"},
				{typ: "code", text: "jotxt serve --addr :58680 --db ./data/jotxt.db", props: map[string]any{"language": "bash"}},
			},
		},
		{
			id: "pg_reading", title: "Reading Notes", icon: "📖", tags: []string{"books"}, updated: day(1),
			blocks: []seedBlock{
				{typ: "heading2", text: "Currently reading"},
				{typ: "bullet", text: "The Art of Doing Science and Engineering — Richard Hamming"},
				{typ: "bullet", text: "A Pattern Language — Christopher Alexander"},
				{typ: "divider"},
				{typ: "callout", text: "“The purpose of computing is insight, not numbers.” Keep the interface quiet so the thought stays loud.", props: map[string]any{"icon": "✳", "title": "Marginalia"}},
			},
		},
		{
			id: "pg_ideas", title: "Quick Ideas", icon: "💡", tags: []string{"ideas"}, updated: day(2),
			blocks: []seedBlock{
				{typ: "text", text: "A tiny, local-only app that turns a stray thought into a note before the thought disappears."},
				{typ: "todo", text: "Prototype a one-key capture overlay"},
				{typ: "todo", text: "Test 48-hour retention with daily pages"},
				{typ: "heading3", text: "Small bets"},
				{typ: "numbered", text: "Keyboard-first capture"},
				{typ: "numbered", text: "Offline by default"},
				{typ: "numbered", text: "No accounts, no cloud"},
			},
		},
		{
			id: "pg_architecture", title: "Architecture Notes", icon: "◈", tags: []string{"engineering"}, updated: day(3),
			blocks: []seedBlock{
				{typ: "heading2", text: "Local-first by default"},
				{typ: "text", text: "The server is a small Go binary that serves static Vue files and a JSON API over SQLite. Rendering happens entirely in the browser, so the server stays boring and fast."},
				{typ: "code", text: "GET /api/pages/:id\nPUT /api/pages/:id/blocks\nGET  /api/search?q=local-first", props: map[string]any{"language": "http"}},
				{typ: "heading3", text: "Decisions"},
				{typ: "todo", text: "One binary, one SQLite file, zero Node runtime", checked: true},
				{typ: "todo", text: "Blocks are saved as an ordered list per page", checked: true},
				{typ: "todo", text: "Autosave coalesces edits every 600 ms"},
			},
		},
		{
			id: "pg_tpl_meeting", title: "Meeting notes", icon: "🗒", cover: "/assets/covers/cover-dawn.svg",
			tags: []string{"work"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "text", text: "Date · Attendees · Context"},
				{typ: "heading2", text: "Agenda"},
				{typ: "bullet", text: "What needs a decision?"},
				{typ: "bullet", text: "What can wait?"},
				{typ: "heading2", text: "Notes"},
				{typ: "text", text: "Capture the useful bits, not the transcript."},
				{typ: "heading2", text: "Actions"},
				{typ: "todo", text: "Owner · task · due date"},
			},
		},
		{
			id: "pg_tpl_reading", title: "Reading log", icon: "📚", cover: "/assets/covers/cover-sand.svg",
			tags: []string{"personal"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "heading2", text: "Book"},
				{typ: "text", text: "Author · finished on · rating"},
				{typ: "heading3", text: "One idea worth keeping"},
				{typ: "quote", text: "A sentence that changed how you think."},
				{typ: "heading3", text: "Notes in my own words"},
				{typ: "bullet", text: "What surprised me?"},
				{typ: "bullet", text: "What will I try?"},
			},
		},
		{
			id: "pg_tpl_review", title: "Weekly review", icon: "◇", cover: "/assets/covers/cover-graphite.svg",
			tags: []string{"ritual"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "heading2", text: "This week"},
				{typ: "todo", text: "What moved forward?"},
				{typ: "todo", text: "What got stuck?"},
				{typ: "heading2", text: "Next week"},
				{typ: "todo", text: "Three things that matter"},
				{typ: "callout", text: "Protect the mornings. Batch the shallow work.", props: map[string]any{"icon": "✳", "title": "One rule"}},
			},
		},
		{
			id: "pg_tpl_project", title: "Project brief", icon: "◻", cover: "/assets/covers/cover-sand.svg",
			tags: []string{"work"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "heading2", text: "Problem"},
				{typ: "text", text: "One paragraph. Who is hurting, and why now?"},
				{typ: "heading2", text: "Outcome"},
				{typ: "text", text: "What becomes true when this ships?"},
				{typ: "heading2", text: "Scope"},
				{typ: "todo", text: "In scope"},
				{typ: "todo", text: "Out of scope"},
				{typ: "heading2", text: "First move"},
				{typ: "text", text: "The smallest useful step."},
			},
		},
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, p := range seeds {
		tags, _ := json.Marshal(p.tags)
		created := p.updated.Add(-72 * time.Hour)
		if _, err := tx.Exec(`INSERT INTO pages (id,owner_id,title,icon,cover,tags,parent_id,position,pinned,is_template,is_public,public_slug,created_at,updated_at,trashed_at)
			VALUES (?,NULL,?,?,?,?,NULL,?,?,?,0,NULL,?,?,NULL)`,
			p.id, p.title, p.icon, p.cover, string(tags), float64(i), boolInt(p.pinned), boolInt(p.template),
			created.Format(time.RFC3339Nano), p.updated.Format(time.RFC3339Nano)); err != nil {
			return err
		}
		for j, b := range p.blocks {
			props := b.props
			if props == nil {
				props = map[string]any{}
			}
			propsJSON, _ := json.Marshal(props)
			if _, err := tx.Exec(`INSERT INTO blocks (id,page_id,type,text,checked,props,position,created_at,updated_at)
				VALUES (?,?,?,?,?,?,?,?,?)`,
				fmt.Sprintf("blk_seed_%s_%02d", p.id, j), p.id, b.typ, b.text, boolInt(b.checked), string(propsJSON),
				float64(j), created.Format(time.RFC3339Nano), p.updated.Format(time.RFC3339Nano)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
