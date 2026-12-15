package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"path"
	"strings"
	"testing"
)

type uploadedAttachment struct {
	URL         string `json:"url"`
	Name        string `json:"name"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

func uploadAttachmentTest(t *testing.T, client *apiClient, name string, data []byte) uploadedAttachment {
	t.Helper()
	status, payload := client.uploadFilePart("/api/attachments", name, data)
	if status != http.StatusCreated {
		t.Fatalf("upload attachment %s: %d %s", name, status, payload)
	}
	var out uploadedAttachment
	if err := json.Unmarshal(payload, &out); err != nil {
		t.Fatalf("decode attachment %s: %v %s", name, err, payload)
	}
	if !strings.HasPrefix(out.URL, "/media/") {
		t.Fatalf("attachment %s has unexpected URL %q", name, out.URL)
	}
	return out
}

func TestAttachmentUploadServesFilesSafely(t *testing.T) {
	admin, base := setupAPI(t)

	text := []byte("hello local attachment\n")
	txt := uploadAttachmentTest(t, admin, "notes.txt", text)
	if txt.Filename != "notes.txt" || txt.Size != int64(len(text)) {
		t.Fatalf("unexpected text attachment metadata: %+v", txt)
	}
	if txt.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("unexpected text content type: %q", txt.ContentType)
	}
	res, err := admin.client.Get(base + txt.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || string(body) != string(text) {
		t.Fatalf("text attachment GET: %d %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Fatalf("text attachment served as %q", got)
	}
	if got := res.Header.Get("Content-Disposition"); strings.HasPrefix(got, "attachment") {
		t.Fatalf("text attachment should preview inline, got %q", got)
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("text attachment is missing nosniff")
	}

	// Active content such as HTML must download as an opaque attachment.
	html := []byte("<!doctype html><script>alert(1)</script>")
	page := uploadAttachmentTest(t, admin, "page.html", html)
	if page.ContentType != "application/octet-stream" {
		t.Fatalf("HTML was not downgraded: %+v", page)
	}
	res, err = admin.client.Get(base + page.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || string(body) != string(html) {
		t.Fatalf("HTML attachment GET: %d %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("HTML attachment served as %q", got)
	}
	if got := res.Header.Get("Content-Disposition"); !strings.HasPrefix(got, "attachment") {
		t.Fatalf("HTML attachment should be forced to download, got %q", got)
	}

	// SVG is also active content and is never served as an inline image.
	svg := uploadAttachmentTest(t, admin, "icon.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	res, err = admin.client.Get(base + svg.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.Header.Get("Content-Type") != "application/octet-stream" ||
		!strings.HasPrefix(res.Header.Get("Content-Disposition"), "attachment") {
		t.Fatalf("SVG attachment headers: %q %q", res.Header.Get("Content-Type"), res.Header.Get("Content-Disposition"))
	}

	// Known image bytes get a canonical extension even when the original name
	// carries a path or mismatched case.
	img := uploadAttachmentTest(t, admin, "../../photo.JPG", notebookPNG)
	if img.Filename != "photo.JPG" || !strings.HasSuffix(img.Name, ".png") || img.ContentType != "image/png" {
		t.Fatalf("unexpected image attachment metadata: %+v", img)
	}
	res, err = admin.client.Get(base + img.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("image attachment served as %q", res.Header.Get("Content-Type"))
	}

	if status, _ := admin.uploadFilePart("/api/attachments", "empty.txt", nil); status != http.StatusBadRequest {
		t.Fatalf("empty attachment should be rejected, got %d", status)
	}

	anon := newAPIClient(t, base)
	if status, _ := anon.uploadFilePart("/api/attachments", "notes.txt", text); status != http.StatusUnauthorized {
		t.Fatalf("anonymous attachment upload should be rejected, got %d", status)
	}
}

func TestAttachmentListedAndUsedByNote(t *testing.T) {
	admin, _ := setupAPI(t)

	txt := uploadAttachmentTest(t, admin, "report.md", []byte("# Report\n\nDetails."))
	status, page := admin.json(http.MethodPost, "/api/pages", map[string]any{"title": "Report note"})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	pageID, _ := page["id"].(string)
	status, _ = admin.json(http.MethodPut, "/api/pages/"+pageID+"/blocks", map[string]any{
		"blocks": []map[string]any{
			{"type": "text", "text": "[report.md](" + txt.URL + ")"},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("save link block: %d", status)
	}

	files, _ := filesByName(t, admin)
	row, ok := files[path.Base(txt.URL)]
	if !ok {
		t.Fatalf("uploaded attachment missing from file listing: %v", files)
	}
	if row["used"] != true || row["contentType"] != "text/plain; charset=utf-8" {
		t.Fatalf("attachment usage or content type wrong: %v", row)
	}
	status, cleaned := admin.json(http.MethodPost, "/api/me/files/cleanup", nil)
	if status != http.StatusOK || cleaned["deleted"] != float64(0) {
		t.Fatalf("used attachment was cleaned up: %d %v", status, cleaned)
	}
	status, deleted := admin.json(http.MethodDelete, "/api/pages/"+pageID+"/permanent?files=1", nil)
	if status != http.StatusOK || deleted["deletedFiles"] != float64(1) {
		t.Fatalf("deleting note did not remove unique attachment: %d %v", status, deleted)
	}
	if status, _ := admin.do(http.MethodGet, txt.URL, nil); status != http.StatusNotFound {
		t.Fatalf("deleted attachment still served: %d", status)
	}
}

func TestAttachmentUploadRejectsOversizedFile(t *testing.T) {
	admin, _ := setupAPI(t)
	oversized := make([]byte, attachmentUploadMax+1)
	status, payload := admin.uploadFilePart("/api/attachments", "too-big.bin", oversized)
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized attachment should be rejected with 413, got %d %s", status, payload)
	}
	status, list := admin.json(http.MethodGet, "/api/me/files", nil)
	if status != http.StatusOK {
		t.Fatalf("list files: %d %v", status, list)
	}
	files, _ := list["files"].([]any)
	if len(files) != 0 {
		t.Fatalf("rejected oversized upload left files behind: %v", files)
	}
}
