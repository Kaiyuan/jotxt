package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"jotxt/internal/store"
)

func (a *API) bootstrap(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	pages, err := a.Store.ListPages(u.ID, false, false)
	if err != nil {
		a.internal(w, err)
		return
	}
	templates, err := a.Store.ListPages(u.ID, false, true)
	if err != nil {
		a.internal(w, err)
		return
	}
	trash, err := a.Store.ListPages(u.ID, true, false)
	if err != nil {
		a.internal(w, err)
		return
	}
	folders, err := a.Store.ListFolders(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		a.internal(w, err)
		return
	}
	usage, _ := a.Store.AIUsage(u.ID)
	prefs, prefsConfigured, err := a.Store.GetPreferences(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{
		"pages":                 pages,
		"templates":             templates,
		"trash":                 trash,
		"folders":               folders,
		"meta":                  a.Store.MetaFor(u.ID),
		"user":                  u,
		"preferences":           prefs,
		"preferencesConfigured": prefsConfigured,
		"site": map[string]any{
			"siteName":            site.SiteName,
			"registrationEnabled": site.RegistrationEnabled,
			"publicPagesEnabled":  site.PublicPagesEnabled,
		},
		"aiUsage": usage,
	})
}

func (a *API) listPages(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	trashed := r.URL.Query().Get("trashed") == "1"
	templates := r.URL.Query().Get("templates") == "1"
	pages, err := a.Store.ListPages(u.ID, trashed, templates)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"pages": pages})
}

func (a *API) getPage(w http.ResponseWriter, r *http.Request) {
	page, err := a.Store.GetPage(userFrom(r).ID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, page)
}

type createPageRequest struct {
	Title      string   `json:"title"`
	Icon       string   `json:"icon"`
	Cover      string   `json:"cover"`
	Tags       []string `json:"tags"`
	TemplateID string   `json:"templateId"`
	FolderID   string   `json:"folderId"`
}

func (a *API) createPage(w http.ResponseWriter, r *http.Request) {
	var req createPageRequest
	if !a.decode(w, r, &req) {
		return
	}
	u := userFrom(r)
	var (
		page *store.PageDetail
		err  error
	)
	if req.TemplateID != "" {
		page, err = a.Store.CreateFromTemplate(u.ID, req.TemplateID, req.FolderID, req.Title)
	} else {
		page, err = a.Store.CreatePageInFolder(u.ID, req.Title, req.Icon, req.Cover, req.Tags, req.FolderID)
	}
	if errors.Is(err, store.ErrFolderNotFound) {
		a.fail(w, http.StatusNotFound, "folder not found")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "template not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, u.ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusCreated, page)
}

func (a *API) patchPage(w http.ResponseWriter, r *http.Request) {
	var patch store.PagePatch
	if !a.decode(w, r, &patch) {
		return
	}
	if patch.IsPublic != nil && *patch.IsPublic {
		site, err := a.Store.GetSiteSettings()
		if err != nil {
			a.internal(w, err)
			return
		}
		if !site.PublicPagesEnabled {
			a.fail(w, http.StatusForbidden, "Public pages are disabled by the administrator")
			return
		}
	}
	page, err := a.Store.PatchPage(userFrom(r).ID, r.PathValue("id"), patch)
	if errors.Is(err, store.ErrFolderNotFound) {
		a.fail(w, http.StatusNotFound, "folder not found")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "page.updated", "pageId": page.ID})
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, page)
}

func (a *API) trashPage(w http.ResponseWriter, r *http.Request) {
	err := a.Store.TrashPage(userFrom(r).ID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "page.removed", "pageId": r.PathValue("id")})
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *API) restorePage(w http.ResponseWriter, r *http.Request) {
	page, err := a.Store.PatchPage(userFrom(r).ID, r.PathValue("id"), store.PagePatch{Trashed: ptr(false)})
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "page.updated", "pageId": page.ID})
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, page)
}

func (a *API) deletePage(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id := r.PathValue("id")
	detail, err := a.Store.GetPage(u.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	candidates := pageMediaNames(detail, u.ID)
	if err := a.Store.DeletePage(u.ID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			a.fail(w, http.StatusNotFound, "page not found")
			return
		}
		a.internal(w, err)
		return
	}
	deletedFiles := 0
	if r.URL.Query().Get("files") == "1" {
		deletedFiles, _, err = a.deleteUnreferencedMedia(u.ID, candidates)
		if err != nil && a.Log != nil {
			a.Log.Printf("clean media after deleting page %s: %v", id, err)
		}
	}
	a.notify(r, u.ID, map[string]any{"type": "page.removed", "pageId": id})
	a.notify(r, u.ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, map[string]any{"ok": true, "deletedFiles": deletedFiles})
}

func (a *API) duplicatePage(w http.ResponseWriter, r *http.Request) {
	page, err := a.Store.DuplicatePage(userFrom(r).ID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusCreated, page)
}

type blocksRequest struct {
	Blocks []store.Block `json:"blocks"`
}

func (a *API) saveBlocks(w http.ResponseWriter, r *http.Request) {
	var req blocksRequest
	if !a.decode(w, r, &req) {
		return
	}
	if len(req.Blocks) > 5000 {
		a.fail(w, http.StatusRequestEntityTooLarge, "too many blocks in one page")
		return
	}
	err := a.Store.SaveBlocks(userFrom(r).ID, r.PathValue("id"), req.Blocks)
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "page.updated", "pageId": r.PathValue("id")})
	a.json(w, http.StatusOK, map[string]any{"ok": true, "savedAt": time.Now().UTC()})
}

type appendBlockRequest struct {
	Text    string         `json:"text"`
	Type    string         `json:"type"`
	Checked bool           `json:"checked"`
	Props   map[string]any `json:"props"`
}

func (a *API) appendBlock(w http.ResponseWriter, r *http.Request) {
	var req appendBlockRequest
	if !a.decode(w, r, &req) {
		return
	}
	text := strings.TrimSpace(req.Text)
	typ := strings.TrimSpace(req.Type)
	if typ == "" {
		typ, text = inferBlock(text)
	}
	if text == "" && typ != "divider" && typ != "image" && typ != "video" {
		a.fail(w, http.StatusBadRequest, "text is required")
		return
	}
	block, err := a.Store.AppendBlock(userFrom(r).ID, r.PathValue("id"), store.Block{
		Type: typ, Text: text, Checked: req.Checked, Props: req.Props,
	})
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "page.updated", "pageId": r.PathValue("id")})
	a.json(w, http.StatusCreated, block)
}

func inferBlock(text string) (string, string) {
	switch {
	case strings.HasPrefix(text, "- [ ] "):
		return "todo", strings.TrimPrefix(text, "- [ ] ")
	case strings.HasPrefix(text, "- [x] "):
		return "todo", strings.TrimPrefix(text, "- [x] ")
	case strings.HasPrefix(text, "- "):
		return "bullet", strings.TrimPrefix(text, "- ")
	case strings.HasPrefix(text, "# "):
		return "heading1", strings.TrimPrefix(text, "# ")
	case strings.HasPrefix(text, "## "):
		return "heading2", strings.TrimPrefix(text, "## ")
	case strings.HasPrefix(text, "> "):
		return "quote", strings.TrimPrefix(text, "> ")
	default:
		return "text", text
	}
}

func (a *API) exportMarkdown(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	page, err := a.Store.GetPage(u.ID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	md, err := a.Store.ExportMarkdown(u.ID, page.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	name := strings.TrimSpace(page.Title)
	if name == "" {
		name = "untitled"
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+sanitizeFilename(name)+".md\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(md))
}

func sanitizeFilename(s string) string {
	replacer := strings.NewReplacer("/", "-", "\\", "-", "\"", "", "\n", " ", "\r", " ")
	return replacer.Replace(s)
}

func (a *API) listTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := a.Store.ListPages(userFrom(r).ID, false, true)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"templates": templates})
}

func (a *API) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if strings.TrimSpace(q) == "" {
		a.json(w, http.StatusOK, map[string]any{"results": []any{}})
		return
	}
	results, err := a.Store.Search(userFrom(r).ID, q, 30)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"results": results})
}

func ptr[T any](v T) *T { return &v }
