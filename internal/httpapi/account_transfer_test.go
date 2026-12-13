package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

// notebookPNG is a minimal PNG header, enough for content sniffing.
var notebookPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func (c *apiClient) uploadFilePart(path, name string, data []byte) (int, []byte) {
	c.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		c.t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		c.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, c.base+path, &body)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	if token := c.csrf(); token != "" {
		req.Header.Set("X-CSRF-Token", token)
	}
	res, err := c.client.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return res.StatusCode, payload
}

func zipWithFiles(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		entry, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func readZipEntries(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	out := map[string][]byte{}
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", file.Name, err)
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("read %s: %v", file.Name, err)
		}
		out[file.Name] = body
	}
	return out
}

func createUserAndLogin(t *testing.T, admin *apiClient, base, username string) *apiClient {
	t.Helper()
	status, body := admin.json(http.MethodPost, "/api/admin/users", map[string]any{
		"username": username, "email": username + "@example.com",
		"password": "Another-Pass-99!", "role": "user",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user %s: %d %v", username, status, body)
	}
	client := newAPIClient(t, base)
	client.json(http.MethodGet, "/api/auth/status", nil)
	if status, body := client.json(http.MethodPost, "/api/auth/login", map[string]any{
		"login": username, "password": "Another-Pass-99!",
	}); status != http.StatusOK {
		t.Fatalf("login %s: %d %v", username, status, body)
	}
	return client
}

func TestAccountNotesExportImportRoundTrip(t *testing.T) {
	admin, base := setupAPI(t)
	// Bob owns only the notes created here, so the export has no demo pages.
	bob := createUserAndLogin(t, admin, base, "bob")
	// New accounts get a seeded welcome note; remove it so the export only
	// contains the notes this test creates.
	if status, list := bob.json(http.MethodGet, "/api/pages", nil); status == http.StatusOK {
		for _, item := range list["pages"].([]any) {
			row, _ := item.(map[string]any)
			if row["title"] == "Welcome to JOTXT" {
				if id, _ := row["id"].(string); id != "" {
					if status, _ := bob.json(http.MethodDelete, "/api/pages/"+id, nil); status != http.StatusOK {
						t.Fatalf("trash welcome note: %d", status)
					}
				}
			}
		}
	}

	code, payload := bob.uploadFilePart("/api/uploads", "logo.png", notebookPNG)
	if code != http.StatusCreated {
		t.Fatalf("upload logo: %d %s", code, payload)
	}
	var media struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(payload, &media); err != nil || media.URL == "" {
		t.Fatalf("decode upload: %v %s", err, payload)
	}

	status, folderResp := bob.json(http.MethodPost, "/api/folders", map[string]any{"name": "Projects"})
	if status != http.StatusCreated {
		t.Fatalf("create folder: %d %v", status, folderResp)
	}
	folder, _ := folderResp["folder"].(map[string]any)
	folderID, _ := folder["id"].(string)
	if folderID == "" {
		t.Fatalf("missing folder id: %v", folderResp)
	}

	status, page := bob.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "Launch plan", "icon": "🚀", "folderId": folderID,
		"tags": []string{"work", "plan"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	pageID, _ := page["id"].(string)
	status, patched := bob.json(http.MethodPatch, "/api/pages/"+pageID, map[string]any{
		"cover": media.URL,
	})
	if status != http.StatusOK {
		t.Fatalf("patch cover: %d %v", status, patched)
	}
	status, _ = bob.json(http.MethodPut, "/api/pages/"+pageID+"/blocks", map[string]any{
		"blocks": []map[string]any{
			{"type": "heading1", "text": "Overview"},
			{"type": "text", "text": "Ship the portable archive."},
			{"type": "todo", "text": "Verify round trip", "checked": true},
			{"type": "image", "text": "Logo", "props": map[string]any{"src": media.URL, "alt": "Logo"}},
			{"type": "code", "text": "fmt.Println(\"hi\")", "props": map[string]any{"language": "go"}},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("save blocks: %d", status)
	}

	status, archive := bob.do(http.MethodGet, "/api/me/export", nil)
	if status != http.StatusOK {
		t.Fatalf("export notes: %d %s", status, archive)
	}
	entries := readZipEntries(t, archive)
	notePath := "notes/Projects/Launch plan.md"
	markdown, ok := entries[notePath]
	if !ok {
		names := make([]string, 0, len(entries))
		for name := range entries {
			names = append(names, name)
		}
		t.Fatalf("missing %s in export: %v", notePath, names)
	}
	text := string(markdown)
	for _, want := range []string{
		"title: \"Launch plan\"",
		"jotxt_folder: \"Projects\"",
		`jotxt_cover: "../../attachments/`,
		`![Logo](../../attachments/`,
		"tags: [\"work\", \"plan\"]",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("markdown export missing %q:\n%s", want, text)
		}
	}
	if _, ok := entries["README.txt"]; !ok {
		t.Fatal("export missing README.txt")
	}
	manifestRaw, ok := entries["manifest.json"]
	if !ok {
		t.Fatal("export missing manifest.json")
	}
	var manifest notesArchive
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if manifest.Format != notesArchiveFormat || manifest.Version != notesArchiveVersion {
		t.Fatalf("unexpected manifest header: %+v", manifest)
	}
	if len(manifest.Notes) != 1 || manifest.Notes[0].Folder != "Projects" {
		t.Fatalf("unexpected manifest notes: %+v", manifest.Notes)
	}
	if len(manifest.Notes[0].Blocks) != 5 || manifest.Notes[0].Blocks[3].Type != "image" {
		t.Fatalf("manifest blocks not preserved: %+v", manifest.Notes[0].Blocks)
	}

	charlie := createUserAndLogin(t, admin, base, "charlie")
	var body []byte
	status, body = charlie.uploadFilePart("/api/me/import", "notes-export.zip", archive)
	if status != http.StatusCreated {
		t.Fatalf("import archive: %d %s", status, body)
	}
	var result struct {
		Notes       int `json:"notes"`
		Folders     int `json:"folders"`
		Attachments int `json:"attachments"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("decode import result: %v %s", err, body)
	}
	if result.Notes != 1 || result.Folders != 1 || result.Attachments != 1 {
		t.Fatalf("unexpected import result: %+v", result)
	}

	status, list := charlie.json(http.MethodGet, "/api/pages", nil)
	if status != http.StatusOK {
		t.Fatalf("list imported pages: %d %v", status, list)
	}
	pages, _ := list["pages"].([]any)
	var importedID string
	for _, item := range pages {
		row, _ := item.(map[string]any)
		if row["title"] == "Launch plan" {
			importedID, _ = row["id"].(string)
		}
	}
	if importedID == "" {
		t.Fatalf("imported note missing: %v", list)
	}
	status, detail := charlie.json(http.MethodGet, "/api/pages/"+importedID, nil)
	if status != http.StatusOK {
		t.Fatalf("get imported page: %d %v", status, detail)
	}
	blocks, _ := detail["blocks"].([]any)
	if len(blocks) != 5 {
		t.Fatalf("imported blocks count: %d %v", len(blocks), detail)
	}
	var importedCover, importedSrc string
	for _, item := range blocks {
		block, _ := item.(map[string]any)
		if block["type"] != "image" {
			continue
		}
		props, _ := block["props"].(map[string]any)
		importedSrc, _ = props["src"].(string)
	}
	importedCover, _ = detail["cover"].(string)
	if !strings.HasPrefix(importedCover, "/media/") || importedCover == media.URL {
		t.Fatalf("cover was not copied into the importing account: %q", importedCover)
	}
	if importedSrc == "" || !strings.HasPrefix(importedSrc, "/media/") || importedSrc == media.URL {
		t.Fatalf("image was not copied into the importing account: %q", importedSrc)
	}
	if status, _ := charlie.do(http.MethodGet, importedSrc, nil); status != http.StatusOK {
		t.Fatalf("imported image not served: %d", status)
	}
	status, folders := charlie.json(http.MethodGet, "/api/folders", nil)
	if status != http.StatusOK {
		t.Fatalf("list folders: %d %v", status, folders)
	}
	foundFolder := false
	for _, item := range folders["folders"].([]any) {
		row, _ := item.(map[string]any)
		if row["name"] == "Projects" && row["id"] == detail["folderId"] {
			foundFolder = true
		}
	}
	if !foundFolder {
		t.Fatalf("imported note did not reuse or create its folder: %v", folders)
	}

	// The importing account can export its own copy losslessly as well.
	if status, again := charlie.do(http.MethodGet, "/api/me/export", nil); status != http.StatusOK {
		t.Fatalf("re-export imported notes: %d %s", status, again)
	}
}

func TestAccountNotesImportGenericMarkdownZip(t *testing.T) {
	admin, _ := setupAPI(t)
	archive := zipWithFiles(t, map[string][]byte{
		"notes/Trip/Beach day.md": []byte("---\ntags: [travel, sun]\n---\n" +
			"# Beach day\n\nA sunny day by the water.\n\n- [x] Swim\n- Pack sunscreen\n\n![Sea](sea.png)\n"),
		"notes/Trip/sea.png": notebookPNG,
	})

	status, body := admin.uploadFilePart("/api/me/import", "trip.zip", archive)
	if status != http.StatusCreated {
		t.Fatalf("import markdown zip: %d %s", status, body)
	}
	var result struct {
		Notes       int `json:"notes"`
		Folders     int `json:"folders"`
		Attachments int `json:"attachments"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Notes != 1 || result.Folders != 1 || result.Attachments != 1 {
		t.Fatalf("unexpected import result: %v %s", err, body)
	}

	status, list := admin.json(http.MethodGet, "/api/pages", nil)
	if status != http.StatusOK {
		t.Fatalf("list pages: %d %v", status, list)
	}
	var pageID string
	for _, item := range list["pages"].([]any) {
		row, _ := item.(map[string]any)
		if row["title"] == "Beach day" {
			pageID, _ = row["id"].(string)
		}
	}
	if pageID == "" {
		t.Fatalf("imported markdown note missing: %v", list)
	}
	status, detail := admin.json(http.MethodGet, "/api/pages/"+pageID, nil)
	if status != http.StatusOK {
		t.Fatalf("get imported markdown note: %d %v", status, detail)
	}
	blocks, _ := detail["blocks"].([]any)
	types := make([]string, 0, len(blocks))
	for _, item := range blocks {
		block, _ := item.(map[string]any)
		types = append(types, block["type"].(string))
	}
	want := []string{"text", "todo", "bullet", "image"}
	if len(types) != len(want) {
		t.Fatalf("unexpected blocks %v in %v", types, detail)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Fatalf("block %d: got %q want %q", i, types[i], want[i])
		}
	}
	tags, _ := detail["tags"].([]any)
	if len(tags) != 2 || tags[0] != "travel" {
		t.Fatalf("front matter tags were not imported: %v", detail["tags"])
	}
	imageProps, _ := blocks[3].(map[string]any)["props"].(map[string]any)
	src, _ := imageProps["src"].(string)
	if !strings.HasPrefix(src, "/media/") {
		t.Fatalf("relative attachment was not uploaded: %q", src)
	}
	if status, _ := admin.do(http.MethodGet, src, nil); status != http.StatusOK {
		t.Fatalf("imported attachment not served: %d", status)
	}
}

func TestAccountNotesImportSingleMarkdownFile(t *testing.T) {
	admin, _ := setupAPI(t)
	status, body := admin.uploadFilePart("/api/me/import", "hello.md", []byte("# Hello\n\nBody text."))
	if status != http.StatusCreated {
		t.Fatalf("import single markdown: %d %s", status, body)
	}
	status, list := admin.json(http.MethodGet, "/api/pages", nil)
	if status != http.StatusOK {
		t.Fatalf("list pages: %d %v", status, list)
	}
	var pageID string
	for _, item := range list["pages"].([]any) {
		row, _ := item.(map[string]any)
		if row["title"] == "Hello" {
			pageID, _ = row["id"].(string)
		}
	}
	if pageID == "" {
		t.Fatalf("single markdown note missing: %v", list)
	}
	_, detail := admin.json(http.MethodGet, "/api/pages/"+pageID, nil)
	blocks, _ := detail["blocks"].([]any)
	if len(blocks) != 1 || blocks[0].(map[string]any)["text"] != "Body text." {
		t.Fatalf("unexpected single markdown blocks: %v", detail["blocks"])
	}
}

func TestAccountNotesImportNonLatinFolder(t *testing.T) {
	admin, _ := setupAPI(t)
	archive := zipWithFiles(t, map[string][]byte{
		"notes/项目/会议记录.md": []byte("---\ntitle: 团队会议\n---\n记录内容。\n"),
	})
	status, body := admin.uploadFilePart("/api/me/import", "cn.zip", archive)
	if status != http.StatusCreated {
		t.Fatalf("import non-Latin archive: %d %s", status, body)
	}
	status, list := admin.json(http.MethodGet, "/api/pages", nil)
	if status != http.StatusOK {
		t.Fatalf("list pages: %d %v", status, list)
	}
	var pageID string
	for _, item := range list["pages"].([]any) {
		row, _ := item.(map[string]any)
		if row["title"] == "团队会议" {
			pageID, _ = row["id"].(string)
		}
	}
	if pageID == "" {
		t.Fatalf("non-Latin note missing: %v", list)
	}
	_, detail := admin.json(http.MethodGet, "/api/pages/"+pageID, nil)
	if folderID, _ := detail["folderId"].(string); folderID == "" {
		t.Fatalf("non-Latin folder was not created: %v", detail)
	}
	status, folders := admin.json(http.MethodGet, "/api/folders", nil)
	if status != http.StatusOK {
		t.Fatalf("list folders: %d %v", status, folders)
	}
	found := false
	for _, item := range folders["folders"].([]any) {
		row, _ := item.(map[string]any)
		if row["name"] == "项目" && row["id"] == detail["folderId"] {
			found = true
		}
	}
	if !found {
		t.Fatalf("non-Latin folder name was not preserved: %v", folders)
	}
}

func TestAccountNotesImportRejectsUnsafeOrInvalidArchives(t *testing.T) {
	admin, _ := setupAPI(t)
	_, before := admin.json(http.MethodGet, "/api/pages", nil)
	beforePages := len(before["pages"].([]any))

	cases := []struct {
		name  string
		files map[string][]byte
	}{
		{"traversal.zip", map[string][]byte{"../../evil.md": []byte("# Evil")}},
		{"empty.zip", map[string][]byte{"readme.txt": []byte("nothing here")}},
	}
	for _, tc := range cases {
		status, body := admin.uploadFilePart("/api/me/import", tc.name, zipWithFiles(t, tc.files))
		if status != http.StatusBadRequest {
			t.Fatalf("%s should be rejected: %d %s", tc.name, status, body)
		}
	}
	if status, body := admin.uploadFilePart("/api/me/import", "broken.zip", []byte("not a zip")); status != http.StatusBadRequest {
		t.Fatalf("broken archive should be rejected: %d %s", status, body)
	}

	status, list := admin.json(http.MethodGet, "/api/pages", nil)
	if status != http.StatusOK {
		t.Fatalf("list pages: %d %v", status, list)
	}
	if pages, _ := list["pages"].([]any); len(pages) != beforePages {
		t.Fatalf("rejected archives created notes: %v", list)
	}
}
