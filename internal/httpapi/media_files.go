package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"jotxt/internal/store"
)

type mediaFileNote struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Trashed  bool   `json:"trashed"`
	Template bool   `json:"template"`
}

type mediaFile struct {
	Name        string          `json:"name"`
	URL         string          `json:"url"`
	Size        int64           `json:"size"`
	ContentType string          `json:"contentType"`
	Modified    time.Time       `json:"modified"`
	Used        bool            `json:"used"`
	Notes       []mediaFileNote `json:"notes"`
}

type mediaFileSummary struct {
	TotalCount  int   `json:"totalCount"`
	UnusedCount int   `json:"unusedCount"`
	TotalSize   int64 `json:"totalSize"`
	UnusedSize  int64 `json:"unusedSize"`
}

// userPageDetails loads active, trashed, and user-owned template pages. Media
// references in any of them keep a file alive, including notes that can still
// be restored from Trash.
func (a *API) userPageDetails(ownerID string) ([]*store.PageDetail, error) {
	lists := make([][]store.Page, 0, 3)
	for _, query := range []struct {
		trashed   bool
		templates bool
	}{
		{false, false},
		{true, false},
		{false, true},
	} {
		pages, err := a.Store.ListPages(ownerID, query.trashed, query.templates)
		if err != nil {
			return nil, err
		}
		lists = append(lists, pages)
	}

	seen := map[string]bool{}
	out := make([]*store.PageDetail, 0)
	for _, pages := range lists {
		for _, page := range pages {
			if page.OwnerID != ownerID || seen[page.ID] {
				continue
			}
			detail, err := a.Store.GetPage(ownerID, page.ID)
			if err != nil {
				return nil, err
			}
			seen[page.ID] = true
			out = append(out, detail)
		}
	}
	return out, nil
}

func pageMediaNames(detail *store.PageDetail, ownerID string) map[string]bool {
	urls := map[string]bool{}
	collectMediaURLs(detail.Cover, urls)
	for _, block := range detail.Blocks {
		collectMediaURLs(block.Text, urls)
		collectPropsMedia(block.Props, urls)
	}
	prefix := "/media/" + ownerID + "/"
	names := map[string]bool{}
	for mediaURL := range urls {
		if !strings.HasPrefix(mediaURL, prefix) {
			continue
		}
		name := path.Base(mediaURL)
		if name == "" || name == "." || name == "/" || strings.Contains(name, "..") {
			continue
		}
		names[name] = true
	}
	return names
}

func (a *API) userMediaReferences(ownerID string) (map[string][]mediaFileNote, error) {
	details, err := a.userPageDetails(ownerID)
	if err != nil {
		return nil, err
	}
	refs := map[string][]mediaFileNote{}
	for _, detail := range details {
		note := mediaFileNote{
			ID: detail.ID, Title: strings.TrimSpace(detail.Title),
			Trashed: detail.TrashedAt != nil, Template: detail.IsTemplate,
		}
		for name := range pageMediaNames(detail, ownerID) {
			refs[name] = append(refs[name], note)
		}
	}
	for name := range refs {
		sort.Slice(refs[name], func(i, j int) bool {
			return refs[name][i].Title < refs[name][j].Title
		})
	}
	return refs, nil
}

func (a *API) scanUserMedia(ownerID string) ([]mediaFile, mediaFileSummary, error) {
	refs, err := a.userMediaReferences(ownerID)
	if err != nil {
		return nil, mediaFileSummary{}, err
	}
	dir := filepath.Join(a.FilesDir, ownerID)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []mediaFile{}, mediaFileSummary{}, nil
	}
	if err != nil {
		return nil, mediaFileSummary{}, err
	}

	files := make([]mediaFile, 0, len(entries))
	var summary mediaFileSummary
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, ".") || filepath.Base(name) != name {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		notes := refs[name]
		if notes == nil {
			notes = []mediaFileNote{}
		}
		contentType, _ := mediaContentType(name)
		file := mediaFile{
			Name: name, URL: "/media/" + ownerID + "/" + name,
			Size: info.Size(), ContentType: contentType, Modified: info.ModTime().UTC(),
			Used: len(notes) > 0, Notes: notes,
		}
		if !file.Used {
			summary.UnusedCount++
			summary.UnusedSize += file.Size
		}
		summary.TotalCount++
		summary.TotalSize += file.Size
		files = append(files, file)
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].Used != files[j].Used {
			return !files[i].Used
		}
		if !files[i].Modified.Equal(files[j].Modified) {
			return files[i].Modified.After(files[j].Modified)
		}
		return files[i].Name < files[j].Name
	})
	return files, summary, nil
}

func (a *API) removeUserMedia(ownerID, name string) (int64, error) {
	if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") {
		return 0, os.ErrInvalid
	}
	full := filepath.Join(a.FilesDir, ownerID, name)
	info, err := os.Stat(full)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, os.ErrInvalid
	}
	if err := os.Remove(full); err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// deleteUnreferencedMedia removes the candidate files that no remaining page
// references. It is used after a page is permanently deleted and for the
// one-click cleanup of orphaned files.
func (a *API) deleteUnreferencedMedia(ownerID string, candidates map[string]bool) (int, int64, error) {
	if len(candidates) == 0 {
		return 0, 0, nil
	}
	refs, err := a.userMediaReferences(ownerID)
	if err != nil {
		return 0, 0, err
	}
	var deleted int
	var bytes int64
	for name := range candidates {
		if len(refs[name]) > 0 {
			continue
		}
		size, err := a.removeUserMedia(ownerID, name)
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrInvalid) {
			continue
		}
		if err != nil {
			continue
		}
		deleted++
		bytes += size
	}
	return deleted, bytes, nil
}

func (a *API) listUserFiles(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	files, summary, err := a.scanUserMedia(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{
		"files":       files,
		"totalCount":  summary.TotalCount,
		"unusedCount": summary.UnusedCount,
		"totalSize":   summary.TotalSize,
		"unusedSize":  summary.UnusedSize,
	})
}

func (a *API) cleanupUnusedFiles(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	files, _, err := a.scanUserMedia(u.ID)
	if err != nil {
		a.internal(w, err)
		return
	}
	candidates := map[string]bool{}
	for _, file := range files {
		if !file.Used {
			candidates[file.Name] = true
		}
	}
	deleted, bytes, err := a.deleteUnreferencedMedia(u.ID, candidates)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.audit(r, u, "files.cleanup", u.ID, fmt.Sprintf("%d files, %d bytes", deleted, bytes))
	a.json(w, http.StatusOK, map[string]any{
		"ok":      true,
		"deleted": deleted,
		"bytes":   bytes,
	})
}
