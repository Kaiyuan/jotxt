package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"jotxt/internal/secure"
	"jotxt/internal/version"
)

const userCols = `id,username,email,password_hash,role,status,ai_provider,ai_base_url,ai_model,ai_key_enc,ai_enabled,ai_quota,created_at,updated_at,last_login_at`

const userColsU = `u.id,u.username,u.email,u.password_hash,u.role,u.status,u.ai_provider,u.ai_base_url,u.ai_model,u.ai_key_enc,u.ai_enabled,u.ai_quota,u.created_at,u.updated_at,u.last_login_at`

func scanUser(sc interface{ Scan(...any) error }) (*User, error) {
	var u User
	var aiEnabled int
	var lastLogin sql.NullString
	var createdAt, updatedAt string
	err := sc.Scan(&u.ID, &u.Username, &u.Email, &u.passwordHash, &u.Role, &u.Status,
		&u.AIProvider, &u.AIBaseURL, &u.AIModel, &u.aiKeyEnc, &aiEnabled, &u.AIQuota,
		&createdAt, &updatedAt, &lastLogin)
	if err != nil {
		return nil, err
	}
	u.AIEnabled = aiEnabled == 1
	u.AIKeySet = u.aiKeyEnc != ""
	u.CreatedAt = parseTime(createdAt)
	u.UpdatedAt = parseTime(updatedAt)
	if lastLogin.Valid {
		t := parseTime(lastLogin.String)
		u.LastLoginAt = &t
	}
	return &u, nil
}

func (s *Store) NeedsSetup() (bool, error) {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role='admin' AND status='active'`).Scan(&count); err != nil {
		return false, err
	}
	return count == 0, nil
}

func (s *Store) CountAdmins() (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role='admin' AND status='active'`).Scan(&count)
	return count, err
}

func (s *Store) CreateUser(username, email, password, role string, welcome bool) (*User, error) {
	username = secure.NormalizeUsername(username)
	email = strings.TrimSpace(email)
	if !secure.ValidUsername(username) {
		return nil, secure.ErrInvalidUsername
	}
	if !secure.ValidEmail(email) {
		return nil, secure.ErrInvalidEmail
	}
	if err := secure.ValidatePassword(password); err != nil {
		return nil, err
	}
	if role != "admin" {
		role = "user"
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE lower(username)=lower(?)`, username).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("%w: username already exists", ErrConflict)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE lower(email)=lower(?)`, email).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("%w: email already exists", ErrConflict)
	}
	hash, err := secure.HashPassword(password)
	if err != nil {
		return nil, err
	}
	id := newID("usr")
	ts := now()
	_, err = s.db.Exec(`INSERT INTO users (id,username,email,password_hash,role,status,ai_enabled,ai_quota,created_at,updated_at)
		VALUES (?,?,?,?,?,'active',1,-1,?,?)`, id, username, email, hash, role, ts, ts)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, fmt.Errorf("%w: username or email already exists", ErrConflict)
		}
		return nil, err
	}
	u, err := s.GetUser(id)
	if err != nil {
		return nil, err
	}
	if welcome && role == "user" {
		_ = s.createWelcomePage(id)
	}
	return u, nil
}

func (s *Store) createWelcomePage(ownerID string) error {
	detail, err := s.CreatePage(ownerID, "Welcome to JOTXT", "👋", "", []string{"welcome"})
	if err != nil {
		return err
	}
	blocks := []Block{
		{Type: "heading2", Text: "A quiet place for the thoughts you want to keep."},
		{Type: "text", Text: "This is your private workspace. Create pages, use Markdown shortcuts, and publish a note when you want to share it."},
		{Type: "todo", Text: "Write your first note"},
		{Type: "todo", Text: "Create an API key for the browser extension"},
		{Type: "todo", Text: "Connect your AI provider in Settings"},
		{Type: "quote", Text: "The best note is the one you actually write down."},
	}
	return s.SaveBlocks(ownerID, detail.ID, blocks)
}

func (s *Store) AssignOrphanPages(ownerID string) error {
	_, err := s.db.Exec(`UPDATE pages SET owner_id=? WHERE owner_id IS NULL AND is_template=0`, ownerID)
	return err
}

func (s *Store) GetUser(id string) (*User, error) {
	u, err := scanUser(s.db.QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	u, err := scanUser(s.db.QueryRow(`SELECT `+userCols+` FROM users WHERE lower(username)=lower(?)`, strings.TrimSpace(username)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *Store) Authenticate(login, password string) (*User, error) {
	login = strings.TrimSpace(login)
	u, err := scanUser(s.db.QueryRow(`SELECT `+userCols+` FROM users WHERE lower(username)=lower(?) OR lower(email)=lower(?)`, login, login))
	if errors.Is(err, sql.ErrNoRows) {
		_ = secure.VerifyPassword(s.dummyHash, password)
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !secure.VerifyPassword(u.passwordHash, password) {
		return nil, ErrNotFound
	}
	if u.Status != "active" {
		return nil, ErrDisabled
	}
	ts := now()
	_, _ = s.db.Exec(`UPDATE users SET last_login_at=?, updated_at=? WHERE id=?`, ts, ts, u.ID)
	u.LastLoginAt = ptrTime(parseTime(ts))
	return u, nil
}

func ptrTime(t time.Time) *time.Time { return &t }

func (s *Store) ListUsers(q string) ([]User, error) {
	query := `SELECT ` + userCols + ` FROM users`
	args := []any{}
	if strings.TrimSpace(q) != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(q)) + "%"
		query += ` WHERE lower(username) LIKE ? OR lower(email) LIKE ?`
		args = append(args, like, like)
	}
	query += ` ORDER BY created_at ASC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

type AdminUserPatch struct {
	Role    string `json:"role"`
	Status  string `json:"status"`
	AIQuota *int   `json:"aiQuota"`
}

func (s *Store) UpdateUserAdmin(id string, patch AdminUserPatch) (*User, error) {
	u, err := s.GetUser(id)
	if err != nil {
		return nil, err
	}
	role := patch.Role
	if role == "" {
		role = u.Role
	}
	if role != "admin" && role != "user" {
		return nil, ErrForbidden
	}
	status := patch.Status
	if status == "" {
		status = u.Status
	}
	if status != "active" && status != "disabled" {
		return nil, ErrForbidden
	}
	losingAdmin := u.Role == "admin" && u.Status == "active" && (role != "admin" || status != "active")
	if losingAdmin {
		count, err := s.CountAdmins()
		if err != nil {
			return nil, err
		}
		if count <= 1 {
			return nil, fmt.Errorf("%w: cannot demote the last active administrator", ErrForbidden)
		}
	}
	quota := u.AIQuota
	if patch.AIQuota != nil {
		quota = *patch.AIQuota
	}
	_, err = s.db.Exec(`UPDATE users SET role=?,status=?,ai_quota=?,updated_at=? WHERE id=?`, role, status, quota, now(), id)
	if err != nil {
		return nil, err
	}
	if status != "active" {
		_ = s.DeleteUserSessions(id)
	}
	return s.GetUser(id)
}

func (s *Store) UpdateProfile(id, email string) (*User, error) {
	email = strings.TrimSpace(email)
	if !secure.ValidEmail(email) {
		return nil, secure.ErrInvalidEmail
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE lower(email)=lower(?) AND id!=?`, email, id).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("%w: email already exists", ErrConflict)
	}
	_, err := s.db.Exec(`UPDATE users SET email=?,updated_at=? WHERE id=?`, email, now(), id)
	if err != nil {
		return nil, err
	}
	return s.GetUser(id)
}

func (s *Store) SetPassword(id, password string) error {
	if err := secure.ValidatePassword(password); err != nil {
		return err
	}
	hash, err := secure.HashPassword(password)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`UPDATE users SET password_hash=?,updated_at=? WHERE id=?`, hash, now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	_ = s.DeleteUserSessions(id)
	return nil
}

func (s *Store) DeleteUser(id string) error {
	u, err := s.GetUser(id)
	if err != nil {
		return err
	}
	if u.Role == "admin" && u.Status == "active" {
		count, err := s.CountAdmins()
		if err != nil {
			return err
		}
		if count <= 1 {
			return fmt.Errorf("%w: cannot delete the last active administrator", ErrForbidden)
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM blocks WHERE page_id IN (SELECT id FROM pages WHERE owner_id=?)`, id); err != nil {
		return err
	}
	for _, q := range []string{
		`DELETE FROM folders WHERE owner_id=?`,
		`DELETE FROM pages WHERE owner_id=?`,
		`DELETE FROM sessions WHERE user_id=?`,
		`DELETE FROM api_keys WHERE user_id=?`,
		`DELETE FROM ai_usage WHERE user_id=?`,
		`DELETE FROM users WHERE id=?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

/* ---------------------------------------------------------------- sessions */

func (s *Store) CreateSession(userID, ip, userAgent string, ttl time.Duration) (string, error) {
	token, err := secure.RandomToken(32)
	if err != nil {
		return "", err
	}
	ts := time.Now().UTC()
	expires := ts.Add(ttl)
	if _, err := s.db.Exec(`INSERT INTO sessions (id,user_id,created_at,expires_at,last_seen_at,ip,user_agent)
		VALUES (?,?,?,?,?,?,?)`, secure.HashToken(token), userID, ts.Format(time.RFC3339Nano),
		expires.Format(time.RFC3339Nano), ts.Format(time.RFC3339Nano), ip, trimUA(userAgent)); err != nil {
		return "", err
	}
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, ts.Format(time.RFC3339Nano))
	return token, nil
}

func trimUA(v string) string {
	if len(v) > 300 {
		return v[:300]
	}
	return v
}

func (s *Store) UserBySession(token string) (*User, error) {
	if strings.TrimSpace(token) == "" {
		return nil, ErrNotFound
	}
	hash := secure.HashToken(token)
	u, err := scanUser(s.db.QueryRow(`SELECT `+userColsU+` FROM users u
		JOIN sessions s ON s.user_id=u.id WHERE s.id=? AND s.expires_at>?`, hash, now()))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Status != "active" {
		return nil, ErrDisabled
	}
	_, _ = s.db.Exec(`UPDATE sessions SET last_seen_at=? WHERE id=?`, now(), hash)
	return u, nil
}

func (s *Store) DeleteSession(token string) {
	if token == "" {
		return
	}
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE id=?`, secure.HashToken(token))
}

func (s *Store) DeleteUserSessions(userID string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id=?`, userID)
	return err
}

/* ---------------------------------------------------------------- API keys */

type CreatedAPIKey struct {
	Key    APIKey `json:"key"`
	Secret string `json:"secret"`
}

func (s *Store) CreateAPIKey(userID, name string) (*CreatedAPIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Browser extension"
	}
	if len(name) > 60 {
		name = name[:60]
	}
	token, err := secure.RandomToken(24)
	if err != nil {
		return nil, err
	}
	secret := "jxt_" + token
	prefix := secret
	if len(prefix) > 14 {
		prefix = prefix[:14]
	}
	id := newID("key")
	ts := now()
	_, err = s.db.Exec(`INSERT INTO api_keys (id,user_id,name,key_hash,key_prefix,created_at)
		VALUES (?,?,?,?,?,?)`, id, userID, name, secure.HashToken(secret), prefix, ts)
	if err != nil {
		return nil, err
	}
	return &CreatedAPIKey{
		Key:    APIKey{ID: id, Name: name, Prefix: prefix, CreatedAt: parseTime(ts)},
		Secret: secret,
	}, nil
}

func (s *Store) ListAPIKeys(userID string) ([]APIKey, error) {
	rows, err := s.db.Query(`SELECT id,name,key_prefix,created_at,last_used_at FROM api_keys
		WHERE user_id=? AND revoked_at IS NULL ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []APIKey{}
	for rows.Next() {
		var k APIKey
		var created string
		var last sql.NullString
		if err := rows.Scan(&k.ID, &k.Name, &k.Prefix, &created, &last); err != nil {
			return nil, err
		}
		k.CreatedAt = parseTime(created)
		if last.Valid {
			t := parseTime(last.String)
			k.LastUsedAt = &t
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (s *Store) RevokeAPIKey(userID, id string) error {
	res, err := s.db.Exec(`UPDATE api_keys SET revoked_at=? WHERE id=? AND user_id=? AND revoked_at IS NULL`, now(), id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UserByAPIKey(secret string) (*User, error) {
	secret = strings.TrimSpace(secret)
	if !strings.HasPrefix(secret, "jxt_") {
		return nil, ErrNotFound
	}
	hash := secure.HashToken(secret)
	u, err := scanUser(s.db.QueryRow(`SELECT `+userColsU+` FROM users u
		JOIN api_keys k ON k.user_id=u.id WHERE k.key_hash=? AND k.revoked_at IS NULL`, hash))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Status != "active" {
		return nil, ErrDisabled
	}
	_, _ = s.db.Exec(`UPDATE api_keys SET last_used_at=? WHERE key_hash=?`, now(), hash)
	return u, nil
}

/* ---------------------------------------------------------------- invites */

type CreatedInvite struct {
	Invite Invite `json:"invite"`
	Code   string `json:"code"`
}

func (s *Store) CreateInvite(email, role, createdBy string, ttl time.Duration) (*CreatedInvite, error) {
	email = strings.TrimSpace(email)
	if email != "" && !secure.ValidEmail(email) {
		return nil, secure.ErrInvalidEmail
	}
	if role != "admin" {
		role = "user"
	}
	code, err := secure.RandomToken(18)
	if err != nil {
		return nil, err
	}
	secret := "inv_" + code
	id := newID("inv")
	ts := time.Now().UTC()
	var expires any
	if ttl > 0 {
		expires = ts.Add(ttl).Format(time.RFC3339Nano)
	}
	_, err = s.db.Exec(`INSERT INTO invites (id,code_hash,email,role,created_by,expires_at,created_at)
		VALUES (?,?,?,?,?,?,?)`, id, secure.HashToken(secret), email, role, nullIfEmpty(createdBy), expires, ts.Format(time.RFC3339Nano))
	if err != nil {
		return nil, err
	}
	inv := Invite{ID: id, Email: email, Role: role, CreatedBy: createdBy, CreatedAt: ts}
	if ttl > 0 {
		t := ts.Add(ttl)
		inv.ExpiresAt = &t
	}
	return &CreatedInvite{Invite: inv, Code: secret}, nil
}

func (s *Store) ListInvites() ([]Invite, error) {
	rows, err := s.db.Query(`SELECT id,email,role,created_by,expires_at,used_at,used_by,created_at
		FROM invites ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Invite{}
	for rows.Next() {
		var inv Invite
		var created string
		var expires, used sql.NullString
		var createdBy, usedBy sql.NullString
		if err := rows.Scan(&inv.ID, &inv.Email, &inv.Role, &createdBy, &expires, &used, &usedBy, &created); err != nil {
			return nil, err
		}
		inv.CreatedBy = nullString(createdBy)
		inv.UsedBy = nullString(usedBy)
		inv.CreatedAt = parseTime(created)
		if expires.Valid {
			t := parseTime(expires.String)
			inv.ExpiresAt = &t
		}
		if used.Valid {
			t := parseTime(used.String)
			inv.UsedAt = &t
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (s *Store) ValidateInvite(code, email string) (*Invite, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, ErrNotFound
	}
	if !strings.HasPrefix(code, "inv_") {
		code = "inv_" + code
	}
	row := s.db.QueryRow(`SELECT id,email,role,created_by,expires_at,created_at FROM invites
		WHERE code_hash=? AND used_at IS NULL`, secure.HashToken(code))
	var inv Invite
	var created string
	var expires sql.NullString
	var createdBy sql.NullString
	if err := row.Scan(&inv.ID, &inv.Email, &inv.Role, &createdBy, &expires, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if expires.Valid {
		t := parseTime(expires.String)
		if time.Now().UTC().After(t) {
			return nil, ErrNotFound
		}
		inv.ExpiresAt = &t
	}
	inv.CreatedBy = nullString(createdBy)
	inv.CreatedAt = parseTime(created)
	if inv.Email != "" && !strings.EqualFold(inv.Email, strings.TrimSpace(email)) {
		return nil, ErrForbidden
	}
	return &inv, nil
}

func (s *Store) ConsumeInvite(code, email, userID string) error {
	code = strings.TrimSpace(code)
	if !strings.HasPrefix(code, "inv_") {
		code = "inv_" + code
	}
	res, err := s.db.Exec(`UPDATE invites SET used_at=?, used_by=? WHERE code_hash=? AND used_at IS NULL`,
		now(), userID, secure.HashToken(code))
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteInvite(id string) error {
	res, err := s.db.Exec(`DELETE FROM invites WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

/* ---------------------------------------------------------------- audit */

func (s *Store) Audit(actorID, actorName, action, target, detail, ip string) {
	_, _ = s.db.Exec(`INSERT INTO audit_log (id,actor_id,actor_name,action,target,detail,ip,created_at)
		VALUES (?,?,?,?,?,?,?,?)`, newID("aud"), actorID, actorName, action, target, detail, ip, now())
}

func (s *Store) ListAudit(limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id,actor_id,actor_name,action,target,detail,ip,created_at
		FROM audit_log ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var a AuditEntry
		var actor, created string
		if err := rows.Scan(&a.ID, &actor, &a.ActorName, &a.Action, &a.Target, &a.Detail, &a.IP, &created); err != nil {
			return nil, err
		}
		a.ActorID = actor
		a.CreatedAt = parseTime(created)
		out = append(out, a)
	}
	return out, rows.Err()
}

/* ---------------------------------------------------------------- user AI */

type AIConfig struct {
	Provider string  `json:"provider"`
	BaseURL  string  `json:"baseUrl"`
	Model    string  `json:"model"`
	APIKey   string  `json:"apiKey,omitempty"`
	KeySet   bool    `json:"keySet"`
	Enabled  bool    `json:"enabled"`
	Quota    int     `json:"quota"`
	Usage    AIUsage `json:"usage"`
	Source   string  `json:"source"` // user or admin default
}

type AIConfigPatch struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey"`
	ClearKey bool   `json:"clearKey"`
	Enabled  *bool  `json:"enabled"`
}

func (s *Store) GetAIConfig(userID string) (*AIConfig, error) {
	u, err := s.GetUser(userID)
	if err != nil {
		return nil, err
	}
	cfg := &AIConfig{
		Provider: u.AIProvider,
		BaseURL:  u.AIBaseURL,
		Model:    u.AIModel,
		KeySet:   u.aiKeyEnc != "",
		Enabled:  u.AIEnabled,
		Quota:    u.AIQuota,
	}
	if cfg.KeySet {
		cfg.APIKey, _ = secure.Decrypt(s.key, u.aiKeyEnc)
	}
	cfg.Usage, _ = s.AIUsage(userID)
	return cfg, nil
}

func (s *Store) SaveAIConfig(userID string, patch AIConfigPatch) (*AIConfig, error) {
	u, err := s.GetUser(userID)
	if err != nil {
		return nil, err
	}
	provider := strings.TrimSpace(patch.Provider)
	baseURL := strings.TrimRight(strings.TrimSpace(patch.BaseURL), "/")
	model := strings.TrimSpace(patch.Model)
	if len(provider) > 40 || len(baseURL) > 500 || len(model) > 120 {
		return nil, ErrForbidden
	}
	keyEnc := u.aiKeyEnc
	if patch.ClearKey {
		keyEnc = ""
	}
	if strings.TrimSpace(patch.APIKey) != "" {
		keyEnc, err = secure.Encrypt(s.key, strings.TrimSpace(patch.APIKey))
		if err != nil {
			return nil, err
		}
	}
	enabled := u.AIEnabled
	if patch.Enabled != nil {
		enabled = *patch.Enabled
	}
	_, err = s.db.Exec(`UPDATE users SET ai_provider=?,ai_base_url=?,ai_model=?,ai_key_enc=?,ai_enabled=?,updated_at=? WHERE id=?`,
		provider, baseURL, model, keyEnc, boolInt(enabled), now(), userID)
	if err != nil {
		return nil, err
	}
	return s.GetAIConfig(userID)
}

func (s *Store) AIUsage(userID string) (AIUsage, error) {
	start := time.Now().UTC().Format("2006-01")
	var usage AIUsage
	err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(prompt_chars),0), COALESCE(SUM(completion_chars),0)
		FROM ai_usage WHERE user_id=? AND substr(created_at,1,7)=?`, userID, start).
		Scan(&usage.Requests, &usage.PromptChar, &usage.ReplyChar)
	return usage, err
}

func (s *Store) RecordAIUsage(userID, provider, model string, promptChars, completionChars int) error {
	_, err := s.db.Exec(`INSERT INTO ai_usage (id,user_id,provider,model,prompt_chars,completion_chars,created_at)
		VALUES (?,?,?,?,?,?,?)`, newID("aiu"), userID, provider, model, promptChars, completionChars, now())
	return err
}

/* ---------------------------------------------------------------- admin stats */

func (s *Store) AdminStats(filesSize int64) (AdminStats, error) {
	st := AdminStats{Version: version.Version, FilesSize: filesSize}
	queries := []struct {
		q   string
		dst *int
	}{
		{`SELECT COUNT(*) FROM users`, &st.Users},
		{`SELECT COUNT(*) FROM users WHERE role='admin' AND status='active'`, &st.Admins},
		{`SELECT COUNT(*) FROM pages WHERE is_template=0 AND trashed_at IS NULL`, &st.Pages},
		{`SELECT COUNT(*) FROM pages WHERE is_public=1 AND trashed_at IS NULL`, &st.PublicPages},
		{`SELECT COUNT(*) FROM blocks`, &st.Blocks},
		{`SELECT COUNT(*) FROM pages WHERE trashed_at IS NOT NULL AND is_template=0`, &st.Trash},
		{`SELECT COUNT(*) FROM ai_usage WHERE substr(created_at,1,7)=strftime('%Y-%m','now')`, &st.AIRequests},
	}
	for _, item := range queries {
		if err := s.db.QueryRow(item.q).Scan(item.dst); err != nil {
			return st, err
		}
	}
	if info, err := os.Stat(s.path); err == nil {
		st.DatabaseSize = info.Size()
	}
	return st, nil
}
