package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

func (s *Store) GetPublicUser(username string) (*PublicUser, error) {
	var u PublicUser
	var created string
	err := s.db.QueryRow(`SELECT id,username,created_at FROM users
		WHERE lower(username)=lower(?) AND status='active'`, strings.TrimSpace(username)).
		Scan(&u.ID, &u.Username, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt = parseTime(created)
	return &u, nil
}

func (s *Store) ListPublicPages(username string) ([]Page, error) {
	rows, err := s.db.Query(`SELECT `+pageColsP+`,
		COALESCE((SELECT substr(trim(text),1,200) FROM blocks b
			WHERE b.page_id = pages.id AND trim(b.text) != '' AND b.type != 'divider'
			ORDER BY b.position LIMIT 1), '')
		FROM pages JOIN users ON users.id = pages.owner_id
		WHERE lower(users.username)=lower(?) AND users.status='active'
			AND pages.is_public=1 AND pages.trashed_at IS NULL AND pages.is_template=0
		ORDER BY pages.updated_at DESC`, strings.TrimSpace(username))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pages := []Page{}
	for rows.Next() {
		var p Page
		var owner sql.NullString
		var tags, preview string
		var parent, folder, trashed, publicSlug sql.NullString
		var createdAt, updatedAt string
		var pinned, isTemplate, isPublic int
		if err := rows.Scan(&p.ID, &owner, &p.Title, &p.Icon, &p.Cover, &tags, &parent, &folder, &p.Position, &pinned, &isTemplate, &isPublic, &publicSlug, &createdAt, &updatedAt, &trashed, &preview); err != nil {
			return nil, err
		}
		p.OwnerID = nullString(owner)
		p.Tags = []string{}
		_ = json.Unmarshal([]byte(tags), &p.Tags)
		p.FolderID = nullString(folder)
		p.Pinned = pinned == 1
		p.IsPublic = isPublic == 1
		p.PublicSlug = nullString(publicSlug)
		p.CreatedAt = parseTime(createdAt)
		p.UpdatedAt = parseTime(updatedAt)
		p.Preview = strings.TrimSpace(preview)
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (s *Store) GetPublicPage(username, slug string) (*PageDetail, error) {
	row := s.db.QueryRow(`SELECT `+pageColsP+` FROM pages JOIN users ON users.id = pages.owner_id
		WHERE lower(users.username)=lower(?) AND users.status='active'
			AND pages.public_slug=? AND pages.is_public=1 AND pages.trashed_at IS NULL`, strings.TrimSpace(username), slug)
	p, err := scanPage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	blocks, err := s.Blocks(p.ID)
	if err != nil {
		return nil, err
	}
	return &PageDetail{Page: p, Blocks: blocks}, nil
}
