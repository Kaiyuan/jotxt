package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"jotxt/internal/store"
)

func (a *API) extensionPreflight(w http.ResponseWriter, r *http.Request) {
	a.setCORS(w)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) extensionMe(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	a.json(w, http.StatusOK, map[string]any{
		"user": map[string]any{"username": u.Username, "email": u.Email},
	})
}

func (a *API) extensionFolders(w http.ResponseWriter, r *http.Request) {
	folders, err := a.Store.ListFolders(userFrom(r).ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"folders": folders})
}

type captureRequest struct {
	URL        string        `json:"url"`
	Title      string        `json:"title"`
	Selection  string        `json:"selection"`
	Text       string        `json:"text"`
	HTML       string        `json:"html"`
	Mode       string        `json:"mode"`
	Background string        `json:"background"`
	Color      string        `json:"color"`
	Tags       []string      `json:"tags"`
	FolderID   string        `json:"folderId"`
	Blocks     []store.Block `json:"blocks"`
}

// captureBlockTypes is the subset of editor blocks the extension may submit.
var captureBlockTypes = map[string]bool{
	"text": true, "heading1": true, "heading2": true, "heading3": true,
	"bullet": true, "numbered": true, "todo": true, "quote": true,
	"callout": true, "code": true, "divider": true, "webclip": true,
	"image": true, "video": true, "table": true,
}

func normalizeCaptureBlocks(blocks []store.Block) []store.Block {
	out := make([]store.Block, 0, len(blocks))
	for _, block := range blocks {
		block.ID = ""
		block.PageID = ""
		typ := strings.TrimSpace(block.Type)
		if typ == "" {
			typ = "text"
		}
		if !captureBlockTypes[typ] {
			typ = "text"
		}
		block.Type = typ
		block.Text = truncateText(block.Text, 8000)
		if typ != "image" && typ != "video" && typ != "divider" && strings.TrimSpace(block.Text) == "" {
			continue
		}
		if (typ == "image" || typ == "video") && strings.TrimSpace(propString(block.Props, "src")) == "" {
			continue
		}
		out = append(out, block)
		if len(out) >= 400 {
			break
		}
	}
	return out
}

func (a *API) extensionCapture(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var req captureRequest
	if !a.decode(w, r, &req) {
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if req.URL != "" {
		parsed, err := url.Parse(req.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			a.fail(w, http.StatusBadRequest, "url must be an http(s) URL")
			return
		}
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		if parsed, err := url.Parse(req.URL); err == nil && parsed.Host != "" {
			title = parsed.Host
		} else {
			title = "Web clip"
		}
	}
	title = truncateText(title, 200)
	body := strings.TrimSpace(req.Selection)
	if body == "" {
		body = strings.TrimSpace(req.Text)
	}
	body = truncateText(body, 50000)
	html := strings.TrimSpace(req.HTML)
	mode := req.Mode
	if mode != "selection" {
		mode = "page"
	}
	tags := []string{"web-clip"}
	for _, tag := range req.Tags {
		tag = strings.TrimSpace(strings.TrimPrefix(tag, "#"))
		if tag == "" || len(tag) > 30 {
			continue
		}
		tags = append(tags, tag)
		if len(tags) >= 20 {
			break
		}
	}
	page, err := a.Store.CreatePageInFolder(u.ID, title, "🔖", "", tags, strings.TrimSpace(req.FolderID))
	if errors.Is(err, store.ErrFolderNotFound) {
		page, err = a.Store.CreatePageInFolder(u.ID, title, "🔖", "", tags, "")
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	blocks := normalizeCaptureBlocks(req.Blocks)
	if len(blocks) > 0 {
		if req.URL != "" {
			blocks = append(blocks, store.Block{Type: "text", Text: "Source: " + req.URL})
		}
	} else if html != "" {
		props := map[string]any{
			"html":        html,
			"sourceUrl":   req.URL,
			"sourceTitle": title,
			"mode":        mode,
			"capturedAt":  time.Now().UTC().Format(time.RFC3339),
		}
		if background := strings.TrimSpace(req.Background); background != "" {
			props["background"] = background
		}
		if color := strings.TrimSpace(req.Color); color != "" {
			props["color"] = color
		}
		blocks = append(blocks, store.Block{Type: "webclip", Text: body, Props: props})
	} else {
		if req.URL != "" {
			blocks = append(blocks, store.Block{Type: "text", Text: "Source: " + req.URL})
		}
		if req.Selection != "" {
			blocks = append(blocks, store.Block{Type: "quote", Text: body})
		} else if body != "" {
			paragraphs := splitClip(body)
			for _, p := range paragraphs {
				blocks = append(blocks, store.Block{Type: "text", Text: p})
				if len(blocks) >= 80 {
					break
				}
			}
		}
	}
	if len(blocks) == 0 {
		blocks = append(blocks, store.Block{Type: "text", Text: title})
	}
	if err := a.Store.SaveBlocks(u.ID, page.ID, blocks); err != nil {
		_ = a.Store.DeletePage(u.ID, page.ID)
		a.internal(w, err)
		return
	}
	a.audit(r, u, "extension.capture", page.ID, title)
	a.notify(r, u.ID, map[string]any{"type": "lists"})
	a.notify(r, u.ID, map[string]any{"type": "page.updated", "pageId": page.ID})
	base := requestBaseURL(r)
	a.json(w, http.StatusCreated, map[string]any{
		"page": map[string]any{"id": page.ID, "title": page.Title, "publicSlug": page.PublicSlug},
		"url":  base + "/p/" + url.PathEscape(page.ID),
	})
}

func truncateText(value string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func splitClip(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	parts := strings.Split(text, "\n\n")
	out := []string{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		for len(part) > 6000 {
			cut := strings.LastIndex(part[:6000], "\n")
			if cut < 2000 {
				cut = 6000
			}
			out = append(out, strings.TrimSpace(part[:cut]))
			part = strings.TrimSpace(part[cut:])
		}
		if part != "" {
			out = append(out, part)
		}
	}
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
