package httpapi

import (
	"encoding/json"
	"net/http"
	"path"
	"testing"
)

func uploadTestMedia(t *testing.T, client *apiClient, name string) string {
	t.Helper()
	status, payload := client.uploadFilePart("/api/uploads", name, notebookPNG)
	if status != http.StatusCreated {
		t.Fatalf("upload %s: %d %s", name, status, payload)
	}
	var uploaded struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(payload, &uploaded); err != nil || uploaded.URL == "" {
		t.Fatalf("decode upload %s: %v %s", name, err, payload)
	}
	return uploaded.URL
}

func createPageWithMedia(t *testing.T, client *apiClient, title string, media ...string) string {
	t.Helper()
	status, page := client.json(http.MethodPost, "/api/pages", map[string]any{"title": title, "icon": "🖼️"})
	if status != http.StatusCreated {
		t.Fatalf("create page %s: %d %v", title, status, page)
	}
	id, _ := page["id"].(string)
	blocks := make([]map[string]any, 0, len(media))
	for _, url := range media {
		blocks = append(blocks, map[string]any{
			"type": "image", "text": "A file", "props": map[string]any{"src": url},
		})
	}
	status, _ = client.json(http.MethodPut, "/api/pages/"+id+"/blocks", map[string]any{"blocks": blocks})
	if status != http.StatusOK {
		t.Fatalf("save media blocks for %s: %d", title, status)
	}
	return id
}

func filesByName(t *testing.T, client *apiClient) (map[string]map[string]any, map[string]any) {
	t.Helper()
	status, body := client.json(http.MethodGet, "/api/me/files", nil)
	if status != http.StatusOK {
		t.Fatalf("list files: %d %v", status, body)
	}
	out := map[string]map[string]any{}
	rows, _ := body["files"].([]any)
	for _, item := range rows {
		file, _ := item.(map[string]any)
		name, _ := file["name"].(string)
		out[name] = file
	}
	return out, body
}

func TestMediaFilesListingCleanupAndPageDeletion(t *testing.T) {
	admin, _ := setupAPI(t)

	sharedURL := uploadTestMedia(t, admin, "shared.png")
	uniqueURL := uploadTestMedia(t, admin, "unique.png")
	orphanURL := uploadTestMedia(t, admin, "orphan.png")

	pageA := createPageWithMedia(t, admin, "Page A", sharedURL, uniqueURL)
	pageB := createPageWithMedia(t, admin, "Page B", sharedURL)

	sharedName := path.Base(sharedURL)
	uniqueName := path.Base(uniqueURL)
	orphanName := path.Base(orphanURL)

	files, summary := filesByName(t, admin)
	if len(files) != 3 {
		t.Fatalf("expected three files, got %v", files)
	}
	if summary["unusedCount"] != float64(1) {
		t.Fatalf("expected one unused file: %v", summary)
	}
	if files[orphanName]["used"] != false {
		t.Fatalf("orphan should be unused: %v", files[orphanName])
	}
	if files[sharedName]["used"] != true {
		t.Fatalf("shared file should be used: %v", files[sharedName])
	}
	notes, _ := files[sharedName]["notes"].([]any)
	if len(notes) != 2 {
		t.Fatalf("shared file should list two notes: %v", files[sharedName])
	}

	// Deleting the orphan through the one-click cleanup removes only that file.
	status, cleaned := admin.json(http.MethodPost, "/api/me/files/cleanup", nil)
	if status != http.StatusOK || cleaned["deleted"] != float64(1) {
		t.Fatalf("cleanup: %d %v", status, cleaned)
	}
	if status, _ := admin.do(http.MethodGet, orphanURL, nil); status != http.StatusNotFound {
		t.Fatalf("orphan still served after cleanup: %d", status)
	}
	files, _ = filesByName(t, admin)
	if len(files) != 2 {
		t.Fatalf("expected two files after cleanup: %v", files)
	}

	// Permanently deleting A with files=1 removes its unique file but keeps the
	// file shared with B.
	status, deleted := admin.json(http.MethodDelete, "/api/pages/"+pageA+"/permanent?files=1", nil)
	if status != http.StatusOK || deleted["deletedFiles"] != float64(1) {
		t.Fatalf("delete page A with files: %d %v", status, deleted)
	}
	if status, _ := admin.do(http.MethodGet, uniqueURL, nil); status != http.StatusNotFound {
		t.Fatalf("unique file still served after page deletion: %d", status)
	}
	if status, _ := admin.do(http.MethodGet, sharedURL, nil); status != http.StatusOK {
		t.Fatalf("shared file was removed with one note: %d", status)
	}
	files, _ = filesByName(t, admin)
	if _, ok := files[uniqueName]; ok {
		t.Fatalf("unique file still listed: %v", files)
	}
	if _, ok := files[sharedName]; !ok {
		t.Fatalf("shared file missing after page deletion: %v", files)
	}

	// Without files=1 the file remains on disk as an orphan and appears in the
	// unused list.
	status, deleted = admin.json(http.MethodDelete, "/api/pages/"+pageB+"/permanent", nil)
	if status != http.StatusOK || deleted["deletedFiles"] != float64(0) {
		t.Fatalf("delete page B without files: %d %v", status, deleted)
	}
	if status, _ := admin.do(http.MethodGet, sharedURL, nil); status != http.StatusOK {
		t.Fatalf("file should remain without files=1: %d", status)
	}
	files, summary = filesByName(t, admin)
	if files[sharedName]["used"] != false || summary["unusedCount"] != float64(1) {
		t.Fatalf("deleted page file should be unused: %v %v", files[sharedName], summary)
	}
}

func TestMediaFilesAdminDeletionCleanup(t *testing.T) {
	admin, _ := setupAPI(t)

	url := uploadTestMedia(t, admin, "admin.png")
	name := path.Base(url)
	pageID := createPageWithMedia(t, admin, "Admin delete", url)

	status, deleted := admin.json(http.MethodDelete, "/api/admin/pages/"+pageID, nil)
	if status != http.StatusOK || deleted["deletedFiles"] != float64(1) {
		t.Fatalf("admin delete page: %d %v", status, deleted)
	}
	if status, _ := admin.do(http.MethodGet, url, nil); status != http.StatusNotFound {
		t.Fatalf("admin page file still served: %d", status)
	}
	files, _ := filesByName(t, admin)
	if _, ok := files[name]; ok {
		t.Fatalf("admin page file still listed: %v", files)
	}

	// Purging a trashed note also removes media that only that note used.
	url = uploadTestMedia(t, admin, "purge.png")
	name = path.Base(url)
	pageID = createPageWithMedia(t, admin, "Trash purge", url)
	if status, _ := admin.json(http.MethodDelete, "/api/pages/"+pageID, nil); status != http.StatusOK {
		t.Fatalf("trash page: %d", status)
	}
	files, _ = filesByName(t, admin)
	if files[name]["used"] != true {
		t.Fatalf("trashed note file should still be used: %v", files[name])
	}
	status, purged := admin.json(http.MethodPost, "/api/admin/purge-trash", nil)
	if status != http.StatusOK || purged["deletedFiles"] != float64(1) {
		t.Fatalf("purge trash: %d %v", status, purged)
	}
	if status, _ := admin.do(http.MethodGet, url, nil); status != http.StatusNotFound {
		t.Fatalf("purged page file still served: %d", status)
	}
}

func TestMediaFilesTemplateDeletionCleanup(t *testing.T) {
	admin, _ := setupAPI(t)

	url := uploadTestMedia(t, admin, "template.png")
	name := path.Base(url)
	pageID := createPageWithMedia(t, admin, "Media template", url)
	status, template := admin.json(http.MethodPatch, "/api/pages/"+pageID, map[string]any{"isTemplate": true})
	if status != http.StatusOK || template["isTemplate"] != true {
		t.Fatalf("publish template: %d %v", status, template)
	}
	files, _ := filesByName(t, admin)
	notes, _ := files[name]["notes"].([]any)
	if files[name]["used"] != true || len(notes) != 1 || notes[0].(map[string]any)["template"] != true {
		t.Fatalf("template file metadata: %v", files[name])
	}
	status, deleted := admin.json(http.MethodDelete, "/api/templates/"+pageID, nil)
	if status != http.StatusOK || deleted["deletedFiles"] != float64(1) {
		t.Fatalf("delete template: %d %v", status, deleted)
	}
	if status, _ := admin.do(http.MethodGet, url, nil); status != http.StatusNotFound {
		t.Fatalf("template file still served: %d", status)
	}
}

func TestMediaFilesUserIsolation(t *testing.T) {
	admin, base := setupAPI(t)
	url := uploadTestMedia(t, admin, "admin-only.png")
	createPageWithMedia(t, admin, "Admin file", url)

	bob := createUserAndLogin(t, admin, base, "filesbob")
	files, summary := filesByName(t, bob)
	if len(files) != 0 || summary["totalCount"] != float64(0) {
		t.Fatalf("bob sees admin files: %v %v", files, summary)
	}
	status, cleaned := bob.json(http.MethodPost, "/api/me/files/cleanup", nil)
	if status != http.StatusOK || cleaned["deleted"] != float64(0) {
		t.Fatalf("bob cleanup: %d %v", status, cleaned)
	}
	if status, _ := admin.do(http.MethodGet, url, nil); status != http.StatusOK {
		t.Fatalf("bob cleanup removed admin file: %d", status)
	}
}
