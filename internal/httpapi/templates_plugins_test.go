package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"jotxt/internal/store"
)

type apiClient struct {
	t      *testing.T
	base   string
	client *http.Client
	jar    http.CookieJar
}

func newAPIClient(t *testing.T, base string) *apiClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &apiClient{
		t:      t,
		base:   base,
		jar:    jar,
		client: &http.Client{Jar: jar},
	}
}

func (c *apiClient) csrf() string {
	base, _ := url.Parse(c.base)
	for _, cookie := range c.jar.Cookies(base) {
		if cookie.Name == csrfCookie {
			return cookie.Value
		}
	}
	return ""
}

func (c *apiClient) do(method, path string, body any) (int, []byte) {
	c.t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else if raw, ok := body.([]byte); ok {
		reader = bytes.NewReader(raw)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			c.t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, c.base+path, reader)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		if token := c.csrf(); token != "" {
			req.Header.Set("X-CSRF-Token", token)
		}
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

func (c *apiClient) json(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	status, payload := c.do(method, path, body)
	var out map[string]any
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &out); err != nil {
			c.t.Fatalf("%s %s returned non-JSON: %s", method, path, payload)
		}
	}
	return status, out
}

func setupAPI(t *testing.T) (*apiClient, string) {
	t.Helper()
	dataDir := t.TempDir()
	key := []byte("0123456789abcdef0123456789abcdef")
	st, err := store.Open(filepath.Join(dataDir, "jotxt.db"), key)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := os.MkdirAll(filepath.Join(dataDir, "files"), 0o750); err != nil {
		t.Fatal(err)
	}
	web := fstest.MapFS{"public.html": &fstest.MapFile{Data: []byte("<!doctype html>")}}
	api, err := New(st, web, nil, dataDir, filepath.Join(dataDir, "files"), false)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api.Handler())
	t.Cleanup(server.Close)

	admin := newAPIClient(t, server.URL)
	admin.json(http.MethodGet, "/api/auth/status", nil)
	if status, body := admin.json(http.MethodPost, "/api/setup", map[string]any{
		"username": "admin", "email": "admin@example.com", "password": "Correct-Horse-42!",
	}); status != http.StatusCreated {
		t.Fatalf("setup failed: %d %v", status, body)
	}
	return admin, server.URL
}

func TestTemplateHTTPFlowAndPrivacy(t *testing.T) {
	admin, base := setupAPI(t)

	status, page := admin.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "My template", "icon": "📝",
	})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	pageID, _ := page["id"].(string)
	if pageID == "" {
		t.Fatalf("missing page id: %v", page)
	}
	status, updated := admin.json(http.MethodPatch, "/api/pages/"+pageID, map[string]any{
		"isTemplate": true, "title": "Private template", "tags": []string{"personal"},
	})
	if status != http.StatusOK || updated["isTemplate"] != true || updated["isPublic"] != false {
		t.Fatalf("patch template: %d %v", status, updated)
	}

	status, list := admin.json(http.MethodGet, "/api/templates", nil)
	if status != http.StatusOK {
		t.Fatalf("list templates: %d %v", status, list)
	}
	templates, _ := list["templates"].([]any)
	found := false
	for _, item := range templates {
		row, _ := item.(map[string]any)
		if row["id"] == pageID {
			found = true
		}
	}
	if !found {
		t.Fatalf("user template missing from list: %v", list)
	}

	status, doc := admin.json(http.MethodGet, "/api/templates/"+pageID+"/export", nil)
	if status != http.StatusOK || doc["format"] != "jotxt.template" {
		t.Fatalf("export template: %d %v", status, doc)
	}

	// Create a second user and import the document into their private library.
	status, createdUser := admin.json(http.MethodPost, "/api/admin/users", map[string]any{
		"username": "bob", "email": "bob@example.com", "password": "Another-Pass-99!", "role": "user",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user: %d %v", status, createdUser)
	}
	bob := newAPIClient(t, base)
	bob.json(http.MethodGet, "/api/auth/status", nil)
	if status, body := bob.json(http.MethodPost, "/api/auth/login", map[string]any{
		"login": "bob", "password": "Another-Pass-99!",
	}); status != http.StatusOK {
		t.Fatalf("bob login: %d %v", status, body)
	}
	status, imported := bob.json(http.MethodPost, "/api/templates/import", doc)
	if status != http.StatusCreated || imported["isTemplate"] != true {
		t.Fatalf("import template: %d %v", status, imported)
	}
	importedID, _ := imported["id"].(string)
	if importedID == "" {
		t.Fatalf("missing imported id: %v", imported)
	}

	if status, _ := admin.json(http.MethodGet, "/api/templates/"+importedID+"/export", nil); status != http.StatusNotFound {
		t.Fatalf("other user could export imported template: %d", status)
	}
	if status, body := bob.json(http.MethodPost, "/api/pages", map[string]any{
		"templateId": importedID, "title": "From imported",
	}); status != http.StatusCreated {
		t.Fatalf("use imported template: %d %v", status, body)
	}
	if status, _ := admin.json(http.MethodDelete, "/api/templates/"+importedID, nil); status != http.StatusNotFound {
		t.Fatalf("other user could delete imported template: %d", status)
	}
	if status, body := bob.json(http.MethodDelete, "/api/templates/"+importedID, nil); status != http.StatusOK {
		t.Fatalf("owner could not delete imported template: %d %v", status, body)
	}
	if status, _ := bob.json(http.MethodGet, "/api/templates/"+importedID+"/export", nil); status != http.StatusNotFound {
		t.Fatalf("deleted template still exports: %d", status)
	}

	// Built-in templates are read-only.
	if status, _ := admin.json(http.MethodDelete, "/api/templates/pg_tpl_meeting", nil); status != http.StatusNotFound {
		t.Fatalf("built-in template could be deleted: %d", status)
	}
}

func TestPluginHTTPLifecycle(t *testing.T) {
	admin, _ := setupAPI(t)
	// The plugin directory is created by the API and reported to administrators.
	status, listing := admin.json(http.MethodGet, "/api/admin/plugins", nil)
	if status != http.StatusOK {
		t.Fatalf("list plugins: %d %v", status, listing)
	}
	root, _ := listing["dir"].(string)
	if root == "" {
		t.Fatal("admin plugin response did not include the plugin directory")
	}
	pluginDir := filepath.Join(root, "hello")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"id":"hello","name":"Hello","version":"1.2.3","description":"Demo","main":"plugin.js","styles":["plugin.css"]}`
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.js"), []byte("export default { setup() {} }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.css"), []byte(".hello{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	status, listing = admin.json(http.MethodGet, "/api/admin/plugins", nil)
	if status != http.StatusOK {
		t.Fatalf("relist plugins: %d %v", status, listing)
	}
	plugins, _ := listing["plugins"].([]any)
	if len(plugins) != 1 {
		t.Fatalf("expected one plugin, got %v", listing)
	}
	row, _ := plugins[0].(map[string]any)
	if row["enabled"] != true || row["mainUrl"] != "/plugins/hello/plugin.js" {
		t.Fatalf("unexpected plugin view: %v", row)
	}

	if status, _ := admin.do(http.MethodGet, "/plugins/hello/plugin.js", nil); status != http.StatusOK {
		t.Fatalf("plugin asset: %d", status)
	}
	if status, _ := admin.do(http.MethodGet, "/plugins/hello/missing.js", nil); status != http.StatusNotFound {
		t.Fatalf("missing plugin asset: %d", status)
	}
	if status, _ := admin.do(http.MethodGet, "/api/plugins", nil); status != http.StatusOK {
		t.Fatalf("user plugin list: %d", status)
	}

	status, patched := admin.json(http.MethodPatch, "/api/admin/plugins/hello", map[string]any{"enabled": false})
	if status != http.StatusOK {
		t.Fatalf("disable plugin: %d %v", status, patched)
	}
	if status, _ := admin.do(http.MethodGet, "/plugins/hello/plugin.js", nil); status != http.StatusNotFound {
		t.Fatalf("disabled plugin asset still served: %d", status)
	}
	status, payload := admin.do(http.MethodGet, "/api/plugins", nil)
	if status != http.StatusOK || string(payload) == "" {
		t.Fatalf("user plugin list after disable: %d", status)
	}
	if got := string(payload); got != "{\"plugins\":[]}\n" {
		t.Fatalf("disabled plugin leaked to users: %s", got)
	}
}
