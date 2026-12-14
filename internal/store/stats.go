package store

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

// UserStatsPage is the per-note slice of a user's statistics. It carries only
// aggregate counts, not the note body, so the stats endpoint stays small even
// for large workspaces.
type UserStatsPage struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Icon       string    `json:"icon"`
	Tags       []string  `json:"tags"`
	FolderID   string    `json:"folderId,omitempty"`
	IsPublic   bool      `json:"isPublic"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Words      int       `json:"words"`
	Blocks     int       `json:"blocks"`
	Characters int       `json:"characters"`
}

type UserStatsTotals struct {
	Pages       int `json:"pages"`
	Words       int `json:"words"`
	Blocks      int `json:"blocks"`
	Characters  int `json:"characters"`
	Tags        int `json:"tags"`
	Folders     int `json:"folders"`
	PublicPages int `json:"publicPages"`
	Trashed     int `json:"trashed"`
}

type UserStats struct {
	GeneratedAt time.Time       `json:"generatedAt"`
	Totals      UserStatsTotals `json:"totals"`
	Pages       []UserStatsPage `json:"pages"`
}

// StatsFor aggregates page, block, word, tag, folder, and trash counts for one
// account. Active counts exclude trashed pages and templates; word counts use
// the same whitespace-based rule as MetaFor.
func (s *Store) StatsFor(ownerID string) (UserStats, error) {
	stats := UserStats{
		GeneratedAt: time.Now().UTC(),
		Pages:       []UserStatsPage{},
	}

	rows, err := s.db.Query(`
		SELECT p.id, p.title, p.icon, p.tags, p.folder_id, p.is_public,
			p.created_at, p.updated_at,
			COALESCE(SUM(CASE WHEN trim(b.text) != ''
				THEN length(trim(b.text)) - length(replace(trim(b.text), ' ', '')) + 1
				ELSE 0 END), 0),
			COUNT(b.id),
			COALESCE(SUM(length(b.text)), 0)
		FROM pages p
		LEFT JOIN blocks b ON b.page_id = p.id
		WHERE p.owner_id = ? AND p.trashed_at IS NULL AND p.is_template = 0
		GROUP BY p.id
		ORDER BY p.updated_at DESC`, ownerID)
	if err != nil {
		return stats, err
	}
	defer rows.Close()

	tags := map[string]struct{}{}
	for rows.Next() {
		var page UserStatsPage
		var tagsJSON string
		var folderID sql.NullString
		var public int
		var createdAt, updatedAt string
		if err := rows.Scan(
			&page.ID, &page.Title, &page.Icon, &tagsJSON, &folderID, &public,
			&createdAt, &updatedAt,
			&page.Words, &page.Blocks, &page.Characters,
		); err != nil {
			return stats, err
		}
		page.Tags = []string{}
		_ = json.Unmarshal([]byte(tagsJSON), &page.Tags)
		page.FolderID = nullString(folderID)
		page.IsPublic = public == 1
		page.CreatedAt = parseTime(createdAt)
		page.UpdatedAt = parseTime(updatedAt)
		for _, tag := range page.Tags {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags[tag] = struct{}{}
			}
		}
		stats.Totals.Pages++
		stats.Totals.Words += page.Words
		stats.Totals.Blocks += page.Blocks
		stats.Totals.Characters += page.Characters
		if page.IsPublic {
			stats.Totals.PublicPages++
		}
		stats.Pages = append(stats.Pages, page)
	}
	if err := rows.Err(); err != nil {
		return stats, err
	}
	stats.Totals.Tags = len(tags)

	_ = s.db.QueryRow(`SELECT COUNT(*) FROM folders WHERE owner_id = ?`, ownerID).Scan(&stats.Totals.Folders)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE owner_id = ? AND trashed_at IS NOT NULL AND is_template = 0`, ownerID).Scan(&stats.Totals.Trashed)
	return stats, nil
}
