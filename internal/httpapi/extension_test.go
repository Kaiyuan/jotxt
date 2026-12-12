package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

func TestExtensionMediaUploadAndStructuredCapture(t *testing.T) {
	admin, base := setupAPI(t)

	// A minimal PNG signature is enough for content sniffing.
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "pixel.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/extension/v1/media", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", admin.csrf())
	res, err := admin.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("media upload status: %d", res.StatusCode)
	}
	var uploaded struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&uploaded); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(uploaded.URL, "/media/") {
		t.Fatalf("unexpected media URL: %q", uploaded.URL)
	}
	if status, _ := admin.do(http.MethodGet, uploaded.URL, nil); status != http.StatusOK {
		t.Fatalf("uploaded media is not served: %d", status)
	}

	// Text uploads are rejected by the media endpoint.
	var textBody bytes.Buffer
	textWriter := multipart.NewWriter(&textBody)
	textPart, _ := textWriter.CreateFormFile("file", "note.txt")
	_, _ = textPart.Write([]byte("hello"))
	_ = textWriter.Close()
	textReq, _ := http.NewRequest(http.MethodPost, base+"/api/extension/v1/media", &textBody)
	textReq.Header.Set("Content-Type", textWriter.FormDataContentType())
	textReq.Header.Set("X-CSRF-Token", admin.csrf())
	textRes, err := admin.client.Do(textReq)
	if err != nil {
		t.Fatal(err)
	}
	textRes.Body.Close()
	if textRes.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("text upload should be rejected, got %d", textRes.StatusCode)
	}

	status, created := admin.json(http.MethodPost, "/api/extension/v1/capture", map[string]any{
		"url":   "https://example.com/article",
		"title": "A clipped article",
		"text":  "plain fallback",
		"mode":  "page",
		"blocks": []map[string]any{
			{"type": "heading1", "text": "Section title"},
			{"type": "bullet", "text": "First point"},
			{"type": "image", "text": "A photo", "props": map[string]any{
				"src": uploaded.URL, "alt": "Pixel", "width": 1, "height": 1,
			}},
			{"type": "video", "text": "A clip", "props": map[string]any{
				"src": "https://example.com/movie.mp4", "poster": uploaded.URL,
			}},
			{"type": "image", "text": "Broken", "props": map[string]any{"src": "javascript:alert(1)"}},
			{"type": "script", "text": "Unknown type"},
		},
	})
	if status != http.StatusCreated {
		t.Fatalf("capture failed: %d %v", status, created)
	}
	page, _ := created["page"].(map[string]any)
	pageID, _ := page["id"].(string)
	if pageID == "" {
		t.Fatalf("capture did not return a page: %v", created)
	}

	status, detail := admin.json(http.MethodGet, "/api/pages/"+pageID, nil)
	if status != http.StatusOK {
		t.Fatalf("load captured page: %d %v", status, detail)
	}
	blocks, _ := detail["blocks"].([]any)
	if len(blocks) != 7 {
		t.Fatalf("expected six submitted blocks plus a source line, got %d: %v", len(blocks), blocks)
	}
	first, _ := blocks[0].(map[string]any)
	if first["type"] != "heading1" || first["text"] != "Section title" {
		t.Fatalf("heading block lost: %v", first)
	}
	image, _ := blocks[2].(map[string]any)
	props, _ := image["props"].(map[string]any)
	if image["type"] != "image" || props["src"] != uploaded.URL {
		t.Fatalf("image block lost media: %v", image)
	}
	video, _ := blocks[3].(map[string]any)
	videoProps, _ := video["props"].(map[string]any)
	if video["type"] != "video" || videoProps["poster"] != uploaded.URL {
		t.Fatalf("video block lost poster: %v", video)
	}
	broken, _ := blocks[4].(map[string]any)
	if broken["type"] != "text" {
		t.Fatalf("unsafe image should degrade to text: %v", broken)
	}
	unknown, _ := blocks[5].(map[string]any)
	if unknown["type"] != "text" || unknown["text"] != "Unknown type" {
		t.Fatalf("unknown block type should become text: %v", unknown)
	}
	source, _ := blocks[6].(map[string]any)
	if source["text"] != "Source: https://example.com/article" {
		t.Fatalf("source line missing: %v", source)
	}
}

func TestAppendDividerBlockAllowsEmptyText(t *testing.T) {
	admin, _ := setupAPI(t)
	status, page := admin.json(http.MethodPost, "/api/pages", map[string]any{"title": "Divider page"})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	id, _ := page["id"].(string)
	status, block := admin.json(http.MethodPost, "/api/pages/"+id+"/blocks", map[string]any{"type": "divider"})
	if status != http.StatusCreated || block["type"] != "divider" {
		t.Fatalf("append divider: %d %v", status, block)
	}
}
