package httpapi

import (
	"errors"
	"net/http"

	"jotxt/internal/store"
)

func (a *API) listFolders(w http.ResponseWriter, r *http.Request) {
	folders, err := a.Store.ListFolders(userFrom(r).ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"folders": folders})
}

type folderRequest struct {
	Name string `json:"name"`
}

func (a *API) createFolder(w http.ResponseWriter, r *http.Request) {
	var req folderRequest
	if !a.decode(w, r, &req) {
		return
	}
	folder, err := a.Store.CreateFolder(userFrom(r).ID, req.Name)
	if errors.Is(err, store.ErrForbidden) {
		a.fail(w, http.StatusBadRequest, "Folder name is required and must be 80 characters or fewer")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusCreated, map[string]any{"folder": folder})
}

func (a *API) renameFolder(w http.ResponseWriter, r *http.Request) {
	var req folderRequest
	if !a.decode(w, r, &req) {
		return
	}
	folder, err := a.Store.RenameFolder(userFrom(r).ID, r.PathValue("id"), req.Name)
	if errors.Is(err, store.ErrFolderNotFound) {
		a.fail(w, http.StatusNotFound, "folder not found")
		return
	}
	if errors.Is(err, store.ErrForbidden) {
		a.fail(w, http.StatusBadRequest, "Folder name is required and must be 80 characters or fewer")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, map[string]any{"folder": folder})
}

func (a *API) deleteFolder(w http.ResponseWriter, r *http.Request) {
	err := a.Store.DeleteFolder(userFrom(r).ID, r.PathValue("id"))
	if errors.Is(err, store.ErrFolderNotFound) {
		a.fail(w, http.StatusNotFound, "folder not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.notify(r, userFrom(r).ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusOK, map[string]any{"ok": true})
}
