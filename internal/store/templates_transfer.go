package store

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"jotxt/internal/version"
)

// TemplateDocument is the portable JSON format used to move a template between
// JOTXT installations. It deliberately contains no IDs, owners, or timestamps
// that belong to the exporting server.
type TemplateDocument struct {
	Format     string           `json:"format"`
	Version    int              `json:"version"`
	ExportedAt time.Time        `json:"exportedAt,omitempty"`
	AppVersion string           `json:"appVersion,omitempty"`
	Template   TemplateTransfer `json:"template"`
}

type TemplateTransfer struct {
	Title  string          `json:"title"`
	Icon   string          `json:"icon"`
	Cover  string          `json:"cover"`
	Tags   []string        `json:"tags"`
	Blocks []TemplateBlock `json:"blocks"`
}

type TemplateBlock struct {
	Type    string         `json:"type"`
	Text    string         `json:"text"`
	Checked bool           `json:"checked"`
	Props   map[string]any `json:"props,omitempty"`
}

const (
	templateFormat        = "jotxt.template"
	templateFormatVersion = 1
	templateMaxBlocks     = 2000
	templateMaxBlockText  = 200_000
	templateMaxBlockProps = 256 << 10
)

// templateBlockTypes is the set of blocks the editor knows how to render.
// Imports are restricted to it so a template cannot introduce unknown markup.
var templateBlockTypes = map[string]bool{
	"text": true, "heading1": true, "heading2": true, "heading3": true,
	"bullet": true, "numbered": true, "todo": true, "quote": true,
	"callout": true, "code": true, "divider": true, "webclip": true,
	"image": true, "video": true, "table": true,
}

// GetTemplateForUser returns a template visible to ownerID: either a built-in
// template (owner_id IS NULL) or one created by that user. Other users'
// templates are private.
func (s *Store) GetTemplateForUser(ownerID, id string) (*PageDetail, error) {
	row := s.db.QueryRow(`SELECT `+pageCols+` FROM pages
		WHERE id = ? AND is_template = 1 AND trashed_at IS NULL AND (owner_id IS NULL OR owner_id = ?)`, id, ownerID)
	return s.pageDetail(row)
}

// ExportTemplate builds the portable document for a template the user can see.
func (s *Store) ExportTemplate(ownerID, id string) (*TemplateDocument, error) {
	tpl, err := s.GetTemplateForUser(ownerID, id)
	if err != nil {
		return nil, err
	}
	blocks := make([]TemplateBlock, 0, len(tpl.Blocks))
	for _, b := range tpl.Blocks {
		blocks = append(blocks, TemplateBlock{
			Type:    b.Type,
			Text:    b.Text,
			Checked: b.Checked,
			Props:   b.Props,
		})
	}
	return &TemplateDocument{
		Format:     templateFormat,
		Version:    templateFormatVersion,
		ExportedAt: time.Now().UTC(),
		AppVersion: version.Version,
		Template: TemplateTransfer{
			Title:  tpl.Title,
			Icon:   tpl.Icon,
			Cover:  tpl.Cover,
			Tags:   tpl.Tags,
			Blocks: blocks,
		},
	}, nil
}

// ImportTemplate validates and stores a portable template as a private template
// owned by ownerID.
func (s *Store) ImportTemplate(ownerID string, doc TemplateDocument) (*PageDetail, error) {
	if ownerID == "" {
		return nil, ErrForbidden
	}
	if strings.TrimSpace(doc.Format) != templateFormat {
		return nil, fmt.Errorf("%w: expected format %q", ErrInvalidTemplate, templateFormat)
	}
	if doc.Version != templateFormatVersion {
		return nil, fmt.Errorf("%w: unsupported version %d", ErrInvalidTemplate, doc.Version)
	}
	in := doc.Template
	title := clip(in.Title, 500)
	if title == "" {
		title = "Imported template"
	}
	icon := clip(in.Icon, 16)
	if icon == "" {
		icon = "◻"
	}
	if len(in.Blocks) > templateMaxBlocks {
		return nil, fmt.Errorf("%w: too many blocks (maximum %d)", ErrInvalidTemplate, templateMaxBlocks)
	}
	blocks := make([]Block, 0, len(in.Blocks))
	for i, raw := range in.Blocks {
		typ := strings.TrimSpace(raw.Type)
		if typ == "" {
			typ = "text"
		}
		if !templateBlockTypes[typ] {
			return nil, fmt.Errorf("%w: block %d has unsupported type %q", ErrInvalidTemplate, i+1, typ)
		}
		if len(raw.Text) > templateMaxBlockText {
			return nil, fmt.Errorf("%w: block %d is too long", ErrInvalidTemplate, i+1)
		}
		props := raw.Props
		if props == nil {
			props = map[string]any{}
		}
		propsJSON, err := json.Marshal(props)
		if err != nil {
			return nil, fmt.Errorf("%w: block %d has invalid properties", ErrInvalidTemplate, i+1)
		}
		if len(propsJSON) > templateMaxBlockProps {
			return nil, fmt.Errorf("%w: block %d has too much metadata", ErrInvalidTemplate, i+1)
		}
		blocks = append(blocks, Block{
			Type:    typ,
			Text:    raw.Text,
			Checked: raw.Checked,
			Props:   props,
		})
	}
	sanitizeWebClips(blocks)
	sanitizeMediaBlocks(blocks)

	tags := normTags(in.Tags)
	tagsJSON, _ := json.Marshal(tags)
	id := newID("pg")
	ts := now()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var maxPos float64
	_ = tx.QueryRow(`SELECT COALESCE(MAX(position), 0) FROM pages WHERE owner_id = ? AND is_template = 1`, ownerID).Scan(&maxPos)
	if _, err := tx.Exec(`INSERT INTO pages (id,owner_id,title,icon,cover,tags,parent_id,folder_id,position,pinned,is_template,is_public,public_slug,created_at,updated_at,trashed_at)
		VALUES (?,?,?,?,?,?,NULL,NULL,?,0,1,0,NULL,?,?,NULL)`,
		id, ownerID, title, icon, safeCover(in.Cover), string(tagsJSON), maxPos+1, ts, ts); err != nil {
		return nil, err
	}
	for i, b := range blocks {
		propsJSON, _ := json.Marshal(b.Props)
		if _, err := tx.Exec(`INSERT INTO blocks (id,page_id,type,text,checked,props,position,created_at,updated_at)
			VALUES (?,?,?,?,?,?,?,?,?)`,
			newID("blk"), id, b.Type, b.Text, boolInt(b.Checked), string(propsJSON), float64(i), ts, ts); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetPage(ownerID, id)
}

// DeleteTemplate removes a template owned by the user. Built-in templates have
// no owner and can never be deleted through this method.
func (s *Store) DeleteTemplate(ownerID, id string) error {
	res, err := s.db.Exec(`DELETE FROM pages WHERE id = ? AND owner_id = ? AND is_template = 1`, id, ownerID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
