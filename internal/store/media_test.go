package store

import (
	"strings"
	"testing"
)

func TestMediaBlocksSanitizedAndPortable(t *testing.T) {
	s := testStore(t)
	alice, err := s.CreateUser("alice", "alice@example.com", "Another-Pass-99!", "user", true)
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.CreatePage(alice.ID, "Clipped article", "🔖", "", []string{"web-clip"})
	if err != nil {
		t.Fatal(err)
	}
	local := "/media/" + alice.ID + "/photo.png"
	poster := "/media/" + alice.ID + "/poster.jpg"
	if err := s.SaveBlocks(alice.ID, page.ID, []Block{
		{Type: "image", Text: "A caption", Props: map[string]any{
			"src": local, "alt": "Photo", "width": float64(800), "height": float64(600),
		}},
		{Type: "video", Text: "A clip", Props: map[string]any{
			"src": "https://example.com/movie.mp4", "poster": poster, "width": "junk",
		}},
		{Type: "image", Text: "Broken source", Props: map[string]any{"src": "javascript:alert(1)"}},
		{Type: "image", Props: map[string]any{"src": "/media/../secret.png"}},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetPage(alice.ID, page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Blocks) != 4 {
		t.Fatalf("expected four blocks, got %d", len(got.Blocks))
	}
	image := got.Blocks[0]
	if image.Type != "image" || image.Props["src"] != local {
		t.Fatalf("image block not preserved: %#v", image)
	}
	if image.Props["alt"] != "Photo" || image.Props["width"] != float64(800) {
		t.Fatalf("image metadata not preserved: %#v", image.Props)
	}
	video := got.Blocks[1]
	if video.Type != "video" || video.Props["src"] != "https://example.com/movie.mp4" || video.Props["poster"] != poster {
		t.Fatalf("video block not preserved: %#v", video)
	}
	if _, ok := video.Props["width"]; ok {
		t.Fatalf("invalid video width was kept: %#v", video.Props)
	}
	if got.Blocks[2].Type != "text" || got.Blocks[2].Text != "Broken source" {
		t.Fatalf("unsafe image should degrade to text: %#v", got.Blocks[2])
	}
	if got.Blocks[3].Type != "text" {
		t.Fatalf("path traversal image should degrade to text: %#v", got.Blocks[3])
	}
	markdown := RenderMarkdown(got)
	if !strings.Contains(markdown, "![Photo]("+local+")") || !strings.Contains(markdown, "[Video](https://example.com/movie.mp4)") {
		t.Fatalf("media missing from markdown export: %s", markdown)
	}

	// Media survives a template export/import round trip.
	if _, err := s.PatchPage(alice.ID, page.ID, PagePatch{IsTemplate: ptrBool(true)}); err != nil {
		t.Fatal(err)
	}
	doc, err := s.ExportTemplate(alice.ID, page.ID)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.CreateUser("bob", "bob@example.com", "Another-Pass-100!", "user", true)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := s.ImportTemplate(bob.ID, *doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(imported.Blocks) != 4 || imported.Blocks[0].Type != "image" {
		t.Fatalf("imported template lost media: %#v", imported.Blocks)
	}
	if imported.Blocks[0].Props["src"] != local {
		t.Fatalf("imported image source changed: %#v", imported.Blocks[0].Props)
	}
}

func TestSafeMediaURL(t *testing.T) {
	cases := map[string]bool{
		"/media/u/photo.png":            true,
		"/assets/covers/cover-sand.svg": true,
		"https://example.com/a.jpg":     true,
		"http://example.com/a.mp4":      true,
		"javascript:alert(1)":           false,
		"data:image/png;base64,abc":     false,
		"/media/../secret":              false,
		"":                              false,
	}
	for input, want := range cases {
		got := safeMediaURL(input) != ""
		if got != want {
			t.Errorf("safeMediaURL(%q) allowed=%v, want %v", input, got, want)
		}
	}
	if !strings.HasPrefix(safeMediaURL("/media/u/a.png"), "/media/") {
		t.Fatal("media path should be preserved")
	}
}
