package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"jotxt/internal/store"
)

func (a *API) importTemplate(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var doc store.TemplateDocument
	if !a.decode(w, r, &doc) {
		return
	}
	page, err := a.Store.ImportTemplate(u.ID, doc)
	if errors.Is(err, store.ErrInvalidTemplate) {
		a.fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "template.import", page.ID, page.Title)
	a.notify(r, u.ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusCreated, page)
}

func (a *API) exportTemplate(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	doc, err := a.Store.ExportTemplate(u.ID, r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "template not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	name := strings.TrimSpace(doc.Template.Title)
	if name == "" {
		name = "template"
	}
	name = sanitizeFilename(name)
	if len(name) > 80 {
		name = name[:80]
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		a.internal(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name+".jotxt-template.json"))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

func (a *API) deleteTemplate(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id := r.PathValue("id")
	detail, err := a.Store.GetPage(u.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "template not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	candidates := pageMediaNames(detail, u.ID)
	err = a.Store.DeleteTemplate(u.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "template not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	deletedFiles := 0
	if len(candidates) > 0 {
		deletedFiles, _, err = a.deleteUnreferencedMedia(u.ID, candidates)
		if err != nil && a.Log != nil {
			a.Log.Printf("clean media after deleting template %s: %v", id, err)
		}
	}
	a.audit(r, u, "template.delete", id, strconv.Itoa(deletedFiles)+" files")
	a.notify(r, u.ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, map[string]any{"ok": true, "deletedFiles": deletedFiles})
}
