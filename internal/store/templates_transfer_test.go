package store

import (
	"errors"
	"testing"
)

func TestTemplateExportImportAndOwnership(t *testing.T) {
	s := testStore(t)
	alice, err := s.CreateUser("alice", "alice@example.com", "Another-Pass-99!", "user", true)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.CreateUser("bob", "bob@example.com", "Another-Pass-100!", "user", true)
	if err != nil {
		t.Fatal(err)
	}

	page, err := s.CreatePage(alice.ID, "Alice private template", "📝", "/assets/covers/cover-sand.svg", []string{"personal"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveBlocks(alice.ID, page.ID, []Block{
		{Type: "heading2", Text: "Agenda"},
		{Type: "todo", Text: "First action"},
		{Type: "callout", Text: "Keep it short", Props: map[string]any{"icon": "✳", "title": "Rule"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchPage(alice.ID, page.ID, PagePatch{IsTemplate: ptrBool(true)}); err != nil {
		t.Fatal(err)
	}
	// A template must stay private even when a combined patch also sets the
	// public or pinned flags.
	patched, err := s.PatchPage(alice.ID, page.ID, PagePatch{IsPublic: ptrBool(true), Pinned: ptrBool(true)})
	if err != nil {
		t.Fatal(err)
	}
	if patched.IsPublic || patched.Pinned || patched.PublicSlug != "" {
		t.Fatalf("template became public or pinned: %#v", patched.Page)
	}

	doc, err := s.ExportTemplate(alice.ID, page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Format != templateFormat || doc.Version != templateFormatVersion {
		t.Fatalf("unexpected export header: %#v", doc)
	}
	if doc.Template.Title != "Alice private template" || len(doc.Template.Blocks) != 3 {
		t.Fatalf("unexpected export body: %#v", doc.Template)
	}
	if _, err := s.ExportTemplate(bob.ID, page.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other user should not export the template, got %v", err)
	}

	aliceTemplates, err := s.ListPages(alice.ID, false, true)
	if err != nil {
		t.Fatal(err)
	}
	bobTemplates, err := s.ListPages(bob.ID, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(aliceTemplates) != len(bobTemplates)+1 {
		t.Fatalf("expected Alice to have one extra template, got %d vs %d", len(aliceTemplates), len(bobTemplates))
	}

	imported, err := s.ImportTemplate(bob.ID, *doc)
	if err != nil {
		t.Fatal(err)
	}
	if !imported.IsTemplate || imported.OwnerID != bob.ID {
		t.Fatalf("imported template has wrong ownership: %#v", imported.Page)
	}
	if len(imported.Blocks) != 3 {
		t.Fatalf("expected imported blocks, got %d", len(imported.Blocks))
	}
	if _, err := s.GetTemplateForUser(alice.ID, imported.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("imported template should be private to Bob")
	}
	created, err := s.CreateFromTemplate(bob.ID, imported.ID, "", "From Bob's template")
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != "From Bob's template" || len(created.Blocks) != 3 {
		t.Fatalf("unexpected created page: %#v", created)
	}
	if _, err := s.CreateFromTemplate(alice.ID, imported.ID, "", ""); !errors.Is(err, ErrNotFound) {
		t.Fatal("Alice should not be able to use Bob's template")
	}

	if err := s.DeleteTemplate(alice.ID, "pg_tpl_meeting"); !errors.Is(err, ErrNotFound) {
		t.Fatal("built-in templates must not be deletable")
	}
	if err := s.DeleteTemplate(bob.ID, imported.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetTemplateForUser(bob.ID, imported.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("deleted template still exists")
	}
}

func TestImportTemplateRejectsUnsafeDocuments(t *testing.T) {
	s := testStore(t)
	alice, err := s.CreateUser("alice", "alice@example.com", "Another-Pass-99!", "user", true)
	if err != nil {
		t.Fatal(err)
	}
	base := TemplateDocument{
		Format:  templateFormat,
		Version: templateFormatVersion,
		Template: TemplateTransfer{
			Title:  "Unsafe",
			Blocks: []TemplateBlock{{Type: "text", Text: "ok"}},
		},
	}
	if _, err := s.ImportTemplate(alice.ID, base); err != nil {
		t.Fatalf("valid document rejected: %v", err)
	}

	badFormat := base
	badFormat.Format = "other"
	if _, err := s.ImportTemplate(alice.ID, badFormat); !errors.Is(err, ErrInvalidTemplate) {
		t.Fatal("invalid format accepted")
	}
	badVersion := base
	badVersion.Version = 99
	if _, err := s.ImportTemplate(alice.ID, badVersion); !errors.Is(err, ErrInvalidTemplate) {
		t.Fatal("invalid version accepted")
	}
	badType := base
	badType.Template.Blocks = []TemplateBlock{{Type: "script", Text: "alert(1)"}}
	if _, err := s.ImportTemplate(alice.ID, badType); !errors.Is(err, ErrInvalidTemplate) {
		t.Fatal("unknown block type accepted")
	}
}
