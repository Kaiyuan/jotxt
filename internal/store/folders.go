package store

import (
	"database/sql"
	"strings"
	"time"
)

type Folder struct {
	ID        string    `json:"id"`
	OwnerID   string    `json:"ownerId"`
	Name      string    `json:"name"`
	Position  float64   `json:"position"`
	PageCount int       `json:"pageCount"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (s *Store) folderOwned(ownerID, folderID string) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM folders WHERE id=? AND owner_id=?`, folderID, ownerID).Scan(&count)
	return count > 0, err
}

func (s *Store) ListFolders(ownerID string) ([]Folder, error) {
	rows, err := s.db.Query(`SELECT f.id,f.owner_id,f.name,f.position,f.created_at,f.updated_at,
		COALESCE((SELECT COUNT(*) FROM pages p WHERE p.folder_id=f.id AND p.owner_id=f.owner_id AND p.trashed_at IS NULL AND p.is_template=0),0)
		FROM folders f WHERE f.owner_id=? ORDER BY f.position, f.created_at`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Folder{}
	for rows.Next() {
		var f Folder
		var created, updated string
		if err := rows.Scan(&f.ID, &f.OwnerID, &f.Name, &f.Position, &created, &updated, &f.PageCount); err != nil {
			return nil, err
		}
		f.CreatedAt = parseTime(created)
		f.UpdatedAt = parseTime(updated)
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) CreateFolder(ownerID, name string) (*Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return nil, ErrForbidden
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM folders WHERE owner_id=?`, ownerID).Scan(&count); err != nil {
		return nil, err
	}
	if count >= 200 {
		return nil, ErrForbidden
	}
	var maxPos sql.NullFloat64
	_ = s.db.QueryRow(`SELECT MAX(position) FROM folders WHERE owner_id=?`, ownerID).Scan(&maxPos)
	id := newID("fld")
	ts := now()
	_, err := s.db.Exec(`INSERT INTO folders (id,owner_id,name,position,created_at,updated_at)
		VALUES (?,?,?,?,?,?)`, id, ownerID, name, maxPos.Float64+1, ts, ts)
	if err != nil {
		return nil, err
	}
	return s.GetFolder(ownerID, id)
}

func (s *Store) GetFolder(ownerID, id string) (*Folder, error) {
	var f Folder
	var created, updated string
	err := s.db.QueryRow(`SELECT id,owner_id,name,position,created_at,updated_at FROM folders WHERE id=? AND owner_id=?`, id, ownerID).
		Scan(&f.ID, &f.OwnerID, &f.Name, &f.Position, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, ErrFolderNotFound
	}
	if err != nil {
		return nil, err
	}
	f.CreatedAt = parseTime(created)
	f.UpdatedAt = parseTime(updated)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE folder_id=? AND owner_id=? AND trashed_at IS NULL AND is_template=0`, id, ownerID).Scan(&f.PageCount)
	return &f, nil
}

func (s *Store) RenameFolder(ownerID, id, name string) (*Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 80 {
		return nil, ErrForbidden
	}
	res, err := s.db.Exec(`UPDATE folders SET name=?, updated_at=? WHERE id=? AND owner_id=?`, name, now(), id, ownerID)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrFolderNotFound
	}
	return s.GetFolder(ownerID, id)
}

func (s *Store) DeleteFolder(ownerID, id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE pages SET folder_id=NULL WHERE folder_id=? AND owner_id=?`, id, ownerID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM folders WHERE id=? AND owner_id=?`, id, ownerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrFolderNotFound
	}
	return tx.Commit()
}
