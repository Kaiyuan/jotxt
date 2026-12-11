package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type AdminPageRow struct {
	Page
	OwnerUsername string `json:"ownerUsername"`
}

func (s *Store) AdminListPages(q string, publicOnly bool, limit int) ([]AdminPageRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	query := `SELECT ` + pageColsP + `, users.username FROM pages JOIN users ON users.id=pages.owner_id
		WHERE pages.is_template=0`
	args := []any{}
	if strings.TrimSpace(q) != "" {
		query += ` AND (lower(pages.title) LIKE ? OR lower(users.username) LIKE ?)`
		like := "%" + strings.ToLower(strings.TrimSpace(q)) + "%"
		args = append(args, like, like)
	}
	if publicOnly {
		query += ` AND pages.is_public=1`
	}
	query += ` ORDER BY pages.updated_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AdminPageRow{}
	for rows.Next() {
		var row AdminPageRow
		var owner sql.NullString
		var tags string
		var parent, folder, trashed, publicSlug sql.NullString
		var createdAt, updatedAt string
		var pinned, isTemplate, isPublic int
		if err := rows.Scan(&row.ID, &owner, &row.Title, &row.Icon, &row.Cover, &tags, &parent, &folder, &row.Position,
			&pinned, &isTemplate, &isPublic, &publicSlug, &createdAt, &updatedAt, &trashed, &row.OwnerUsername); err != nil {
			return nil, err
		}
		row.OwnerID = nullString(owner)
		row.Tags = []string{}
		_ = json.Unmarshal([]byte(tags), &row.Tags)
		row.FolderID = nullString(folder)
		row.Pinned = pinned == 1
		row.IsTemplate = isTemplate == 1
		row.IsPublic = isPublic == 1
		row.PublicSlug = nullString(publicSlug)
		row.CreatedAt = parseTime(createdAt)
		row.UpdatedAt = parseTime(updatedAt)
		if trashed.Valid {
			t := parseTime(trashed.String)
			row.TrashedAt = &t
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) PurgeTrash(ownerID string) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	query := `SELECT id FROM pages WHERE trashed_at IS NOT NULL AND is_template=0`
	args := []any{}
	if ownerID != "" {
		query += ` AND owner_id=?`
		args = append(args, ownerID)
	}
	rows, err := tx.Query(query, args...)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM blocks WHERE page_id=?`, id); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`DELETE FROM pages WHERE id=?`, id); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(ids), nil
}

// BackupTo writes a consistent SQLite snapshot using VACUUM INTO.
func (s *Store) BackupTo(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	_ = os.Remove(abs)
	escaped := strings.ReplaceAll(abs, "'", "''")
	_, err = s.db.Exec("VACUUM INTO '" + escaped + "'")
	if err != nil {
		return fmt.Errorf("backup database: %w", err)
	}
	return nil
}

func (s *Store) UserPageCounts(userID string) (total int, public int, err error) {
	err = s.db.QueryRow(`SELECT
		COALESCE(SUM(CASE WHEN is_template=0 AND trashed_at IS NULL THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN is_public=1 AND trashed_at IS NULL THEN 1 ELSE 0 END),0)
		FROM pages WHERE owner_id=?`, userID).Scan(&total, &public)
	return
}

func (s *Store) DeletePageAny(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM blocks WHERE page_id=?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM pages WHERE id=? AND is_template=0`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}
