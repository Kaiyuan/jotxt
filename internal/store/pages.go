package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"jotxt/internal/secure"
	"jotxt/internal/version"
)

const pageCols = `id,owner_id,title,icon,cover,tags,parent_id,folder_id,position,pinned,is_template,is_public,public_slug,created_at,updated_at,trashed_at`

const pageColsP = `pages.id,pages.owner_id,pages.title,pages.icon,pages.cover,pages.tags,pages.parent_id,pages.folder_id,pages.position,pages.pinned,pages.is_template,pages.is_public,pages.public_slug,pages.created_at,pages.updated_at,pages.trashed_at`

func scanPage(sc interface{ Scan(...any) error }) (Page, error) {
	var p Page
	var owner sql.NullString
	var tags string
	var parent, folder, trashed, publicSlug sql.NullString
	var createdAt, updatedAt string
	var pinned, isTemplate, isPublic int
	err := sc.Scan(&p.ID, &owner, &p.Title, &p.Icon, &p.Cover, &tags, &parent, &folder, &p.Position, &pinned, &isTemplate, &isPublic, &publicSlug, &createdAt, &updatedAt, &trashed)
	if err != nil {
		return p, err
	}
	p.OwnerID = nullString(owner)
	p.Tags = []string{}
	_ = json.Unmarshal([]byte(tags), &p.Tags)
	p.ParentID = nullString(parent)
	p.FolderID = nullString(folder)
	p.Pinned = pinned == 1
	p.IsTemplate = isTemplate == 1
	p.IsPublic = isPublic == 1
	p.PublicSlug = nullString(publicSlug)
	p.CreatedAt = parseTime(createdAt)
	p.UpdatedAt = parseTime(updatedAt)
	if trashed.Valid {
		v := parseTime(trashed.String)
		p.TrashedAt = &v
	}
	return p, nil
}

func (s *Store) ListPages(ownerID string, trashed bool, templates bool) ([]Page, error) {
	q := `SELECT ` + pageCols + `,
		COALESCE((SELECT substr(trim(text),1,180) FROM blocks b
			WHERE b.page_id = pages.id AND trim(b.text) != '' AND b.type != 'divider'
			ORDER BY b.position LIMIT 1), '')
		FROM pages`
	var args []any
	switch {
	case templates:
		q += ` WHERE is_template = 1 AND trashed_at IS NULL`
		if ownerID != "" {
			q += ` AND (owner_id IS NULL OR owner_id = ?)`
			args = append(args, ownerID)
		}
	case trashed:
		q += ` WHERE owner_id = ? AND trashed_at IS NOT NULL`
		args = append(args, ownerID)
	default:
		q += ` WHERE owner_id = ? AND trashed_at IS NULL AND is_template = 0`
		args = append(args, ownerID)
	}
	q += ` ORDER BY pinned DESC, updated_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pages := []Page{}
	for rows.Next() {
		var p Page
		var owner sql.NullString
		var tags, preview string
		var parent, folder, trashedAt, publicSlug sql.NullString
		var createdAt, updatedAt string
		var pinned, isTemplate, isPublic int
		if err := rows.Scan(&p.ID, &owner, &p.Title, &p.Icon, &p.Cover, &tags, &parent, &folder, &p.Position, &pinned, &isTemplate, &isPublic, &publicSlug, &createdAt, &updatedAt, &trashedAt, &preview); err != nil {
			return nil, err
		}
		p.OwnerID = nullString(owner)
		p.Tags = []string{}
		_ = json.Unmarshal([]byte(tags), &p.Tags)
		p.ParentID = nullString(parent)
		p.FolderID = nullString(folder)
		p.Pinned = pinned == 1
		p.IsTemplate = isTemplate == 1
		p.IsPublic = isPublic == 1
		p.PublicSlug = nullString(publicSlug)
		p.CreatedAt = parseTime(createdAt)
		p.UpdatedAt = parseTime(updatedAt)
		p.Preview = strings.TrimSpace(preview)
		if trashedAt.Valid {
			v := parseTime(trashedAt.String)
			p.TrashedAt = &v
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (s *Store) GetPage(ownerID, id string) (*PageDetail, error) {
	row := s.db.QueryRow(`SELECT `+pageCols+` FROM pages WHERE id = ? AND owner_id = ?`, id, ownerID)
	return s.pageDetail(row)
}

func (s *Store) GetPageAny(id string) (*PageDetail, error) {
	row := s.db.QueryRow(`SELECT `+pageCols+` FROM pages WHERE id = ?`, id)
	return s.pageDetail(row)
}

func (s *Store) pageDetail(row *sql.Row) (*PageDetail, error) {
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

func (s *Store) Blocks(pageID string) ([]Block, error) {
	rows, err := s.db.Query(`SELECT id,page_id,type,text,checked,props,position,created_at,updated_at
		FROM blocks WHERE page_id = ? ORDER BY position, created_at`, pageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	blocks := []Block{}
	for rows.Next() {
		var b Block
		var props, createdAt, updatedAt string
		var checked int
		if err := rows.Scan(&b.ID, &b.PageID, &b.Type, &b.Text, &checked, &props, &b.Position, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		b.Checked = checked == 1
		b.Props = map[string]any{}
		_ = json.Unmarshal([]byte(props), &b.Props)
		b.CreatedAt = parseTime(createdAt)
		b.UpdatedAt = parseTime(updatedAt)
		blocks = append(blocks, b)
	}
	return blocks, rows.Err()
}

func (s *Store) CreatePage(ownerID, title, icon, cover string, tags []string) (*PageDetail, error) {
	return s.CreatePageInFolder(ownerID, title, icon, cover, tags, "")
}

func (s *Store) CreatePageInFolder(ownerID, title, icon, cover string, tags []string, folderID string) (*PageDetail, error) {
	if ownerID == "" {
		return nil, ErrForbidden
	}
	title = clip(title, 500)
	icon = clip(icon, 16)
	cover = safeCover(cover)
	if icon == "" {
		icon = "◻"
	}
	if folderID != "" {
		ok, err := s.folderOwned(ownerID, folderID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrFolderNotFound
		}
	}
	tags = normTags(tags)
	tagsJSON, _ := json.Marshal(tags)
	id := newID("pg")
	ts := now()
	var maxPos sql.NullFloat64
	_ = s.db.QueryRow(`SELECT MAX(position) FROM pages WHERE owner_id = ? AND is_template = 0`, ownerID).Scan(&maxPos)
	pos := maxPos.Float64 + 1
	_, err := s.db.Exec(`INSERT INTO pages (id,owner_id,title,icon,cover,tags,parent_id,folder_id,position,pinned,is_template,is_public,public_slug,created_at,updated_at,trashed_at)
		VALUES (?,?,?,?,?,?,NULL,?,?,0,0,0,NULL,?,?,NULL)`, id, ownerID, title, icon, cover, string(tagsJSON), nullIfEmpty(folderID), pos, ts, ts)
	if err != nil {
		return nil, err
	}
	blockID := newID("blk")
	_, err = s.db.Exec(`INSERT INTO blocks (id,page_id,type,text,checked,props,position,created_at,updated_at)
		VALUES (?,?,'text','',0,'{}',0,?,?)`, blockID, id, ts, ts)
	if err != nil {
		return nil, err
	}
	return s.GetPage(ownerID, id)
}

func (s *Store) PatchPage(ownerID, id string, p PagePatch) (*PageDetail, error) {
	cur, err := s.GetPage(ownerID, id)
	if err != nil {
		return nil, err
	}
	if p.Title != nil {
		cur.Title = clip(*p.Title, 500)
	}
	if p.Icon != nil {
		cur.Icon = clip(*p.Icon, 16)
	}
	if p.Cover != nil {
		cur.Cover = safeCover(*p.Cover)
	}
	if p.Tags != nil {
		cur.Tags = normTags(*p.Tags)
	}
	if p.FolderID != nil {
		folderID := strings.TrimSpace(*p.FolderID)
		if folderID != "" {
			ok, err := s.folderOwned(ownerID, folderID)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, ErrFolderNotFound
			}
		}
		cur.FolderID = folderID
	}
	if p.Pinned != nil {
		cur.Pinned = *p.Pinned
	}
	if p.IsTemplate != nil {
		cur.IsTemplate = *p.IsTemplate
		if cur.IsTemplate {
			// Templates are private starting points, never public notes.
			cur.IsPublic = false
			cur.PublicSlug = ""
			cur.Pinned = false
		}
	}
	if p.PublicSlug != nil && strings.TrimSpace(*p.PublicSlug) != "" {
		slug := secure.Slugify(*p.PublicSlug, 80)
		slug, err = s.uniquePublicSlug(ownerID, slug, id)
		if err != nil {
			return nil, err
		}
		cur.PublicSlug = slug
	}
	if p.IsPublic != nil {
		cur.IsPublic = *p.IsPublic
		if cur.IsPublic && cur.PublicSlug == "" {
			base := secure.Slugify(cur.Title, 80)
			if base == "note" {
				base = "note-" + strings.TrimPrefix(cur.ID, "pg_")
			}
			slug, err := s.uniquePublicSlug(ownerID, base, id)
			if err != nil {
				return nil, err
			}
			cur.PublicSlug = slug
		}
	}
	if cur.IsTemplate {
		// Enforce this last so a combined patch cannot make a template public.
		cur.IsPublic = false
		cur.PublicSlug = ""
		cur.Pinned = false
	}
	trashedAt := cur.TrashedAt
	if p.Trashed != nil {
		if *p.Trashed {
			t := time.Now().UTC()
			trashedAt = &t
			cur.Pinned = false
		} else {
			trashedAt = nil
		}
	}
	cur.UpdatedAt = time.Now().UTC()
	tagsJSON, _ := json.Marshal(cur.Tags)
	var trashed any
	if trashedAt != nil {
		trashed = trashedAt.UTC().Format(time.RFC3339Nano)
	}
	_, err = s.db.Exec(`UPDATE pages SET title=?,icon=?,cover=?,tags=?,folder_id=?,pinned=?,is_template=?,is_public=?,public_slug=?,updated_at=?,trashed_at=? WHERE id=? AND owner_id=?`,
		cur.Title, cur.Icon, cur.Cover, string(tagsJSON), nullIfEmpty(cur.FolderID), boolInt(cur.Pinned), boolInt(cur.IsTemplate),
		boolInt(cur.IsPublic), nullIfEmpty(cur.PublicSlug), cur.UpdatedAt.UTC().Format(time.RFC3339Nano), trashed, id, ownerID)
	if err != nil {
		return nil, err
	}
	return s.GetPage(ownerID, id)
}

func nullIfEmpty(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

func (s *Store) uniquePublicSlug(ownerID, base, excludeID string) (string, error) {
	if base == "" {
		base = "note"
	}
	for i := 1; i <= 200; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		var count int
		err := s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE owner_id=? AND public_slug=? AND id!=?`, ownerID, candidate, excludeID).Scan(&count)
		if err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
	}
	return "", ErrConflict
}

func (s *Store) SaveBlocks(ownerID, pageID string, blocks []Block) error {
	if _, err := s.GetPage(ownerID, pageID); err != nil {
		return err
	}
	sanitizeWebClips(blocks)
	sanitizeMediaBlocks(blocks)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM blocks WHERE page_id = ?`, pageID); err != nil {
		return err
	}
	ts := now()
	for i, b := range blocks {
		if b.ID == "" {
			b.ID = newID("blk")
		}
		if b.Type == "" {
			b.Type = "text"
		}
		props := b.Props
		if props == nil {
			props = map[string]any{}
		}
		propsJSON, _ := json.Marshal(props)
		if _, err := tx.Exec(`INSERT INTO blocks (id,page_id,type,text,checked,props,position,created_at,updated_at)
			VALUES (?,?,?,?,?,?,?,?,?)`,
			b.ID, pageID, b.Type, b.Text, boolInt(b.Checked), string(propsJSON), float64(i), ts, ts); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE pages SET updated_at = ? WHERE id = ? AND owner_id = ?`, ts, pageID, ownerID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) AppendBlock(ownerID, pageID string, b Block) (*Block, error) {
	if _, err := s.GetPage(ownerID, pageID); err != nil {
		return nil, err
	}
	sanitized := []Block{b}
	sanitizeWebClips(sanitized)
	sanitizeMediaBlocks(sanitized)
	b = sanitized[0]
	if b.ID == "" {
		b.ID = newID("blk")
	}
	if b.Type == "" {
		b.Type = "text"
	}
	var maxPos sql.NullFloat64
	_ = s.db.QueryRow(`SELECT MAX(position) FROM blocks WHERE page_id = ?`, pageID).Scan(&maxPos)
	b.Position = maxPos.Float64 + 1
	props := b.Props
	if props == nil {
		props = map[string]any{}
	}
	propsJSON, _ := json.Marshal(props)
	ts := now()
	_, err := s.db.Exec(`INSERT INTO blocks (id,page_id,type,text,checked,props,position,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?)`, b.ID, pageID, b.Type, b.Text, boolInt(b.Checked), string(propsJSON), b.Position, ts, ts)
	if err != nil {
		return nil, err
	}
	_, _ = s.db.Exec(`UPDATE pages SET updated_at = ? WHERE id = ? AND owner_id = ?`, ts, pageID, ownerID)
	b.PageID = pageID
	b.CreatedAt = parseTime(ts)
	b.UpdatedAt = parseTime(ts)
	return &b, nil
}

func (s *Store) TrashPage(ownerID, id string) error {
	res, err := s.db.Exec(`UPDATE pages SET trashed_at = ?, pinned = 0, updated_at = ? WHERE id = ? AND owner_id = ? AND is_template = 0`,
		now(), now(), id, ownerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeletePage(ownerID, id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM blocks WHERE page_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM pages WHERE id = ? AND owner_id = ? AND is_template = 0`, id, ownerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) DuplicatePage(ownerID, id string) (*PageDetail, error) {
	src, err := s.GetPage(ownerID, id)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSpace(src.Title)
	if title == "" {
		title = "Untitled"
	}
	title += " (copy)"
	icon := src.Icon
	if icon == "" {
		icon = "◻"
	}
	detail, err := s.CreatePageInFolder(ownerID, title, icon, src.Cover, src.Tags, src.FolderID)
	if err != nil {
		return nil, err
	}
	if len(src.Blocks) > 0 {
		blocks := make([]Block, 0, len(src.Blocks))
		for _, b := range src.Blocks {
			blocks = append(blocks, Block{ID: newID("blk"), Type: b.Type, Text: b.Text, Checked: b.Checked, Props: b.Props})
		}
		if err := s.SaveBlocks(ownerID, detail.ID, blocks); err != nil {
			return nil, err
		}
	}
	return s.GetPage(ownerID, detail.ID)
}

func (s *Store) CreateFromTemplate(ownerID, templateID, folderID, title string) (*PageDetail, error) {
	tpl, err := s.GetTemplateForUser(ownerID, templateID)
	if err != nil {
		return nil, err
	}
	if !tpl.IsTemplate {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(title) == "" {
		title = tpl.Title
	}
	detail, err := s.CreatePageInFolder(ownerID, title, tpl.Icon, tpl.Cover, tpl.Tags, folderID)
	if err != nil {
		return nil, err
	}
	if len(tpl.Blocks) > 0 {
		blocks := make([]Block, 0, len(tpl.Blocks))
		for _, b := range tpl.Blocks {
			blocks = append(blocks, Block{ID: newID("blk"), Type: b.Type, Text: b.Text, Checked: b.Checked, Props: b.Props})
		}
		if err := s.SaveBlocks(ownerID, detail.ID, blocks); err != nil {
			return nil, err
		}
	}
	return s.GetPage(ownerID, detail.ID)
}

func (s *Store) Search(ownerID, q string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 30
	}
	like := "%" + strings.ToLower(strings.TrimSpace(q)) + "%"
	rows, err := s.db.Query(`SELECT `+pageCols+` FROM pages p
		WHERE p.owner_id = ? AND p.trashed_at IS NULL AND p.is_template = 0 AND (
			lower(p.title) LIKE ? OR EXISTS (
				SELECT 1 FROM blocks b WHERE b.page_id = p.id AND lower(b.text) LIKE ?
			)
		)
		ORDER BY p.updated_at DESC LIMIT ?`, ownerID, like, like, limit)
	if err != nil {
		return nil, err
	}
	matched := []Page{}
	for rows.Next() {
		var p Page
		var owner sql.NullString
		var tags string
		var parent, folder, trashed, publicSlug sql.NullString
		var createdAt, updatedAt string
		var pinned, isTemplate, isPublic int
		if err := rows.Scan(&p.ID, &owner, &p.Title, &p.Icon, &p.Cover, &tags, &parent, &folder, &p.Position, &pinned, &isTemplate, &isPublic, &publicSlug, &createdAt, &updatedAt, &trashed); err != nil {
			rows.Close()
			return nil, err
		}
		p.OwnerID = nullString(owner)
		p.Tags = []string{}
		_ = json.Unmarshal([]byte(tags), &p.Tags)
		p.FolderID = nullString(folder)
		p.Pinned = pinned == 1
		p.IsTemplate = isTemplate == 1
		p.IsPublic = isPublic == 1
		p.PublicSlug = nullString(publicSlug)
		p.CreatedAt = parseTime(createdAt)
		p.UpdatedAt = parseTime(updatedAt)
		matched = append(matched, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	results := []SearchResult{}
	for _, p := range matched {
		blocks, _ := s.Blocks(p.ID)
		snippet, kind := matchingSnippet(blocks, q)
		if snippet == "" {
			snippet = p.Title
			kind = "title"
		}
		results = append(results, SearchResult{Page: p, Snippet: snippet, Match: kind})
	}
	return results, nil
}

func matchingSnippet(blocks []Block, q string) (string, string) {
	q = strings.ToLower(strings.TrimSpace(q))
	for _, b := range blocks {
		text := strings.TrimSpace(b.Text)
		if text == "" {
			continue
		}
		if strings.Contains(strings.ToLower(text), q) {
			if len(text) > 160 {
				idx := strings.Index(strings.ToLower(text), q)
				start := idx - 60
				if start < 0 {
					start = 0
				}
				end := start + 160
				if end > len(text) {
					end = len(text)
				}
				text = "…" + strings.TrimSpace(text[start:end]) + "…"
			}
			return text, b.Type
		}
	}
	return "", ""
}

func (s *Store) ExportMarkdown(ownerID, id string) (string, error) {
	p, err := s.GetPage(ownerID, id)
	if err != nil {
		return "", err
	}
	return RenderMarkdown(p), nil
}

func RenderMarkdown(p *PageDetail) string {
	var sb strings.Builder
	sb.WriteString("# " + p.Title + "\n\n")
	for _, b := range p.Blocks {
		switch b.Type {
		case "heading1":
			sb.WriteString("# " + b.Text + "\n\n")
		case "heading2":
			sb.WriteString("## " + b.Text + "\n\n")
		case "heading3":
			sb.WriteString("### " + b.Text + "\n\n")
		case "bullet":
			sb.WriteString("- " + b.Text + "\n")
		case "numbered":
			sb.WriteString("1. " + b.Text + "\n")
		case "todo":
			box := "[ ]"
			if b.Checked {
				box = "[x]"
			}
			sb.WriteString("- " + box + " " + b.Text + "\n")
		case "quote":
			sb.WriteString("> " + b.Text + "\n\n")
		case "callout":
			title, _ := b.Props["title"].(string)
			icon, _ := b.Props["icon"].(string)
			sb.WriteString("> " + icon + " **" + title + "**\n>\n> " + b.Text + "\n\n")
		case "code":
			lang, _ := b.Props["language"].(string)
			sb.WriteString("```" + lang + "\n" + b.Text + "\n```\n\n")
		case "divider":
			sb.WriteString("---\n\n")
		case "table":
			if strings.TrimSpace(b.Text) != "" {
				sb.WriteString(strings.TrimSpace(b.Text) + "\n\n")
			}
		case "image":
			src, _ := b.Props["src"].(string)
			alt, _ := b.Props["alt"].(string)
			if src != "" {
				sb.WriteString("![" + alt + "](" + src + ")\n\n")
			}
			if strings.TrimSpace(b.Text) != "" {
				sb.WriteString(b.Text + "\n\n")
			}
		case "video":
			src, _ := b.Props["src"].(string)
			if src != "" {
				sb.WriteString("[Video](" + src + ")\n\n")
			}
			if strings.TrimSpace(b.Text) != "" {
				sb.WriteString(b.Text + "\n\n")
			}
		case "webclip":
			source, _ := b.Props["sourceUrl"].(string)
			title, _ := b.Props["sourceTitle"].(string)
			if source != "" {
				if strings.TrimSpace(title) == "" {
					title = source
				}
				sb.WriteString("[" + title + "](" + source + ")\n\n")
			}
			if strings.TrimSpace(b.Text) != "" {
				sb.WriteString(b.Text + "\n\n")
			}
		default:
			if strings.TrimSpace(b.Text) != "" {
				sb.WriteString(b.Text + "\n\n")
			}
		}
	}
	return sb.String()
}

func (s *Store) MetaFor(ownerID string) Meta {
	var pageCount, wordCount int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE owner_id=? AND trashed_at IS NULL AND is_template = 0`, ownerID).Scan(&pageCount)
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(length(trim(text)) - length(replace(trim(text), ' ', '')) + 1), 0)
		FROM blocks b JOIN pages p ON p.id=b.page_id WHERE p.owner_id=? AND trim(text) != ''`, ownerID).Scan(&wordCount)
	return Meta{
		Version:   version.Version,
		Node:      "jotxt",
		Engine:    "Go · SQLite WAL",
		Database:  filepathBase(s.path),
		Started:   s.started.UTC().Format(time.RFC3339),
		PageCount: pageCount,
		WordCount: wordCount,
	}
}

func filepathBase(path string) string {
	parts := strings.Split(strings.TrimRight(path, "/"), "/")
	if len(parts) == 0 {
		return "jotxt.db"
	}
	return parts[len(parts)-1]
}
