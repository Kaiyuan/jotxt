package store

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	key := []byte("0123456789abcdef0123456789abcdef")
	s, err := Open(filepath.Join(dir, "jotxt.db"), key)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSetupAndOwnership(t *testing.T) {
	s := testStore(t)
	needs, err := s.NeedsSetup()
	if err != nil || !needs {
		t.Fatalf("expected setup, got needs=%v err=%v", needs, err)
	}
	admin, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	if needs, _ := s.NeedsSetup(); needs {
		t.Fatal("setup should be complete")
	}
	if err := s.AssignOrphanPages(admin.ID); err != nil {
		t.Fatal(err)
	}
	pages, err := s.ListPages(admin.ID, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) == 0 {
		t.Fatal("expected seed pages assigned to the admin")
	}
	alice, err := s.CreateUser("alice", "alice@example.com", "Another-Pass-99!", "user", true)
	if err != nil {
		t.Fatal(err)
	}
	adminPage, err := s.CreatePage(admin.ID, "Admin note", "◻", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	alicePage, err := s.CreatePage(alice.ID, "Alice note", "◻", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetPage(alice.ID, adminPage.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-user page access to fail, got %v", err)
	}
	if _, err := s.GetPage(admin.ID, alicePage.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-user page access to fail, got %v", err)
	}
}

func TestPublicPageAndSlugUniqueness(t *testing.T) {
	s := testStore(t)
	admin, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	one, err := s.CreatePage(admin.ID, "Public Hello", "◻", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	two, err := s.CreatePage(admin.ID, "Public Hello", "◻", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	one, err = s.PatchPage(admin.ID, one.ID, PagePatch{IsPublic: ptrBool(true)})
	if err != nil {
		t.Fatal(err)
	}
	two, err = s.PatchPage(admin.ID, two.ID, PagePatch{IsPublic: ptrBool(true)})
	if err != nil {
		t.Fatal(err)
	}
	if one.PublicSlug == two.PublicSlug {
		t.Fatalf("expected unique slugs, both were %q", one.PublicSlug)
	}
	if _, err := s.GetPublicPage("admin", one.PublicSlug); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchPage(admin.ID, one.ID, PagePatch{IsPublic: ptrBool(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetPublicPage("admin", one.PublicSlug); !errors.Is(err, ErrNotFound) {
		t.Fatal("private page should not be public")
	}
}

func TestAPIKeysAndInvites(t *testing.T) {
	s := testStore(t)
	admin, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateAPIKey(admin.ID, "Extension")
	if err != nil {
		t.Fatal(err)
	}
	user, err := s.UserByAPIKey(created.Secret)
	if err != nil || user.ID != admin.ID {
		t.Fatalf("api key lookup failed: %v", err)
	}
	if _, err := s.UserByAPIKey("jxt_not-a-real-key"); err == nil {
		t.Fatal("invalid key accepted")
	}
	if err := s.RevokeAPIKey(admin.ID, created.Key.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByAPIKey(created.Secret); err == nil {
		t.Fatal("revoked key accepted")
	}

	invite, err := s.CreateInvite("alice@example.com", "user", admin.ID, 24*60*60*1000000000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ValidateInvite(invite.Code, "wrong@example.com"); err == nil {
		t.Fatal("invite accepted a different email")
	}
	if _, err := s.ValidateInvite(invite.Code, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	alice, err := s.CreateUser("alice", "alice@example.com", "Another-Pass-99!", "user", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConsumeInvite(invite.Code, "alice@example.com", alice.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ValidateInvite(invite.Code, "alice@example.com"); err == nil {
		t.Fatal("used invite accepted")
	}
}

func TestAIConfigEncryptionAndUsage(t *testing.T) {
	s := testStore(t)
	admin, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := s.SaveAIConfig(admin.ID, AIConfigPatch{
		Provider: "custom", BaseURL: "https://example.com/v1", Model: "mock", APIKey: "sk-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "sk-secret" || !cfg.KeySet {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if err := s.RecordAIUsage(admin.ID, "custom", "mock", 10, 5); err != nil {
		t.Fatal(err)
	}
	usage, err := s.AIUsage(admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if usage.Requests != 1 {
		t.Fatalf("usage requests = %d", usage.Requests)
	}
}

func TestSiteSecretsEncrypted(t *testing.T) {
	s := testStore(t)
	site := DefaultSiteSettings()
	pw := "smtp-secret"
	ai := "system-ai-secret"
	if err := s.SaveSiteSettings(site, &pw, &ai); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSiteSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.SMTPPassword != pw || !got.SMTPPasswordSet {
		t.Fatalf("SMTP password not restored: %+v", got)
	}
	if got.DefaultAIKey != ai || !got.DefaultAIKeySet {
		t.Fatalf("AI key not restored: %+v", got)
	}
	var raw string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key='site'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(raw, pw) || strings.Contains(raw, ai) {
		t.Fatal("stored settings leaked secrets")
	}
}

func ptrBool(v bool) *bool { return &v }

func TestFoldersAndPageMove(t *testing.T) {
	s := testStore(t)
	admin, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	folder, err := s.CreateFolder(admin.ID, "Projects")
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.CreatePageInFolder(admin.ID, "Folder page", "◻", "", nil, folder.ID)
	if err != nil {
		t.Fatal(err)
	}
	if page.FolderID != folder.ID {
		t.Fatalf("page folder = %q", page.FolderID)
	}
	folders, err := s.ListFolders(admin.ID)
	if err != nil || len(folders) != 1 || folders[0].PageCount != 1 {
		t.Fatalf("folders = %+v err=%v", folders, err)
	}
	moved, err := s.PatchPage(admin.ID, page.ID, PagePatch{FolderID: ptrString("")})
	if err != nil {
		t.Fatal(err)
	}
	if moved.FolderID != "" {
		t.Fatalf("expected unfiled, got %q", moved.FolderID)
	}
	if _, err := s.PatchPage(admin.ID, page.ID, PagePatch{FolderID: ptrString(folder.ID)}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFolder(admin.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	after, err := s.GetPage(admin.ID, page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.FolderID != "" {
		t.Fatalf("expected folder deletion to unfile pages, got %q", after.FolderID)
	}
}

func ptrString(v string) *string { return &v }

func TestSaveBlocksSanitizesWebClip(t *testing.T) {
	s := testStore(t)
	user, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.CreatePage(user.ID, "Clip", "◻", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	blocks := []Block{{
		Type: "webclip",
		Text: "visible text",
		Props: map[string]any{
			"html": `<div onclick="alert(1)" style="color:#111;position:fixed">
				<script>alert(2)</script><p>Styled</p><a href="javascript:alert(3)">bad</a>
			</div>`,
			"sourceUrl":   "https://example.com/post",
			"sourceTitle": "Example",
			"background":  "red; background-image:url(https://evil.test/x.png)",
			"capturedAt":  "2026-01-01T00:00:00Z",
		},
	}}
	if err := s.SaveBlocks(user.ID, page.ID, blocks); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Blocks(page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || saved[0].Type != "webclip" {
		t.Fatalf("unexpected blocks: %#v", saved)
	}
	html, _ := saved[0].Props["html"].(string)
	for _, bad := range []string{"script", "onclick", "javascript:", "position", "background-image"} {
		if strings.Contains(strings.ToLower(html), bad) {
			t.Fatalf("stored clip leaked %q: %s", bad, html)
		}
	}
	if !strings.Contains(html, "color: #111") || !strings.Contains(html, "Styled") {
		t.Fatalf("stored clip lost safe styling: %s", html)
	}
	if saved[0].Props["background"] != nil {
		t.Fatalf("unsafe background color was kept: %#v", saved[0].Props["background"])
	}
	if saved[0].Props["sourceUrl"] != "https://example.com/post" {
		t.Fatalf("source URL was lost: %#v", saved[0].Props)
	}
}

func TestTemplateCatalogAndTitleOverride(t *testing.T) {
	s := testStore(t)
	templates, err := s.ListPages("", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) < 16 {
		t.Fatalf("expected at least 16 templates, got %d", len(templates))
	}
	found := false
	for _, template := range templates {
		if template.ID == "pg_tpl_daily" {
			found = true
			blocks, err := s.Blocks(template.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(blocks) < 8 {
				t.Fatalf("daily journal template has only %d blocks", len(blocks))
			}
		}
	}
	if !found {
		t.Fatal("daily journal template was not seeded")
	}
	user, err := s.CreateUser("admin", "admin@example.com", "Correct-Horse-42!", "admin", false)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := s.CreateFromTemplate(user.ID, "pg_tpl_daily", "", "今日日志")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "今日日志" {
		t.Fatalf("title override ignored: %q", detail.Title)
	}
	if len(detail.Blocks) < 8 {
		t.Fatalf("created page copied only %d blocks", len(detail.Blocks))
	}
}

func TestTemplateCatalogBackfillsWithoutOverwriting(t *testing.T) {
	s := testStore(t)
	if _, err := s.db.Exec(`DELETE FROM settings WHERE key='template_catalog_version'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DELETE FROM pages WHERE id='pg_tpl_incident'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE pages SET title='My meeting' WHERE id='pg_tpl_meeting'`); err != nil {
		t.Fatal(err)
	}
	if err := s.seedTemplateCatalog(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM pages WHERE id='pg_tpl_incident'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("missing template was not backfilled")
	}
	var title string
	if err := s.db.QueryRow(`SELECT title FROM pages WHERE id='pg_tpl_meeting'`).Scan(&title); err != nil {
		t.Fatal(err)
	}
	if title != "My meeting" {
		t.Fatalf("catalog overwrote an edited template: %q", title)
	}
}
