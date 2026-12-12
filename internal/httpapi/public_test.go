package httpapi

import (
	"bytes"
	"html/template"
	"os"
	"strings"
	"testing"

	"jotxt/internal/store"
)

func TestRenderPublicBlocksEscapesHTML(t *testing.T) {
	blocks := []store.Block{
		{Type: "text", Text: `<script>alert("x")</script>`},
		{Type: "quote", Text: `<img src=x onerror=alert(1)>`},
		{Type: "code", Text: `<b>not html</b>`, Props: map[string]any{"language": "html"}},
		{Type: "callout", Text: `<svg onload=alert(1)>`, Props: map[string]any{"icon": `<x>`, "title": `<y>`}},
	}
	out := string(renderPublicBlocks(blocks))
	for _, bad := range []string{"<script>", "<img", "<svg", "<b>", "<x>", "<y>"} {
		if strings.Contains(out, bad) {
			t.Fatalf("public renderer leaked %q in %s", bad, out)
		}
	}
	for _, want := range []string{"&lt;script&gt;", "&lt;img", "&lt;svg", "&lt;b&gt;"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected escaped %q in %s", want, out)
		}
	}
}

func TestRenderPublicBlocksSanitizesWebClip(t *testing.T) {
	blocks := []store.Block{{
		Type: "webclip",
		Text: "safe text fallback",
		Props: map[string]any{
			"sourceUrl":   "https://example.com/post",
			"sourceTitle": `<b>Title</b>`,
			"background":  "#fff",
			"html": `<div onclick="alert(1)" style="color:#222;position:fixed">
				<script>alert(2)</script>
				<h2>Styled heading</h2>
				<a href="javascript:alert(3)">bad link</a>
				<img src="x.png" onerror="alert(4)">
			</div>`,
		},
	}}
	out := string(renderPublicBlocks(blocks))
	for _, bad := range []string{"script", "onclick", "onerror", "javascript:", "position", `<b>Title</b>`} {
		if strings.Contains(strings.ToLower(out), bad) {
			t.Fatalf("public web clip leaked %q: %s", bad, out)
		}
	}
	for _, want := range []string{
		`class="pub-webclip"`, "background: #fff", "Styled heading",
		`href="https://example.com/post"`, `src="https://example.com/x.png"`,
		"&lt;b&gt;Title&lt;/b&gt;",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in %s", want, out)
		}
	}
}

func TestPublicTemplateEscapesTitle(t *testing.T) {
	tpl, err := template.ParseFS(os.DirFS("../../web"), "public.html")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	err = tpl.ExecuteTemplate(&buf, "public.html", publicView{
		SiteName: "JOTXT", Lang: "en", Kind: "note", Username: "alice",
		Title: `<script>alert("title")</script>`, Description: `<bad>`,
		Content: template.HTML(renderPublicBlocks([]store.Block{{Type: "text", Text: "hello"}})),
		Labels:  publicLabelsFor("en"), Year: 2026,
	})
	if err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	if strings.Contains(html, `<script>alert("title")`) {
		t.Fatal("public title was not escaped")
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("expected escaped title")
	}
}

func TestRenderPublicMediaBlocks(t *testing.T) {
	blocks := []store.Block{
		{Type: "image", Text: "A shot", Props: map[string]any{
			"src": "/media/u/photo.png", "alt": `quoted " alt`, "width": float64(640), "height": float64(480),
		}},
		{Type: "video", Text: "A clip", Props: map[string]any{
			"src": "https://example.com/movie.mp4", "poster": "/media/u/poster.jpg",
		}},
		{Type: "image", Text: "Unsafe", Props: map[string]any{"src": "javascript:alert(1)"}},
	}
	out := string(renderPublicBlocks(blocks))
	if !strings.Contains(out, `<img src="/media/u/photo.png" alt="quoted &#34; alt" loading="lazy"`) {
		t.Fatalf("image markup missing or not escaped: %s", out)
	}
	if !strings.Contains(out, `width="640"`) || !strings.Contains(out, `height="480"`) {
		t.Fatalf("image dimensions missing: %s", out)
	}
	if !strings.Contains(out, `<video controls preload="metadata" src="https://example.com/movie.mp4" poster="/media/u/poster.jpg">`) {
		t.Fatalf("video markup missing: %s", out)
	}
	if strings.Contains(out, "javascript:") {
		t.Fatalf("unsafe media URL was rendered: %s", out)
	}
	if !strings.Contains(out, "Unsafe") {
		t.Fatalf("unsafe image caption should remain as text: %s", out)
	}
}

func TestRenderPublicInlineAndTable(t *testing.T) {
	blocks := []store.Block{
		{Type: "text", Text: "Hello **bold**, *italic*, `code`, and [JOTXT](https://example.com)."},
		{Type: "table", Text: "| Name | **Value** |\n| :--- | ---: |\n| one | `code` |"},
	}
	out := string(renderPublicBlocks(blocks))
	for _, want := range []string{
		"<strong>bold</strong>",
		"<em>italic</em>",
		"<code>code</code>",
		`<a href="https://example.com"`,
		`<table class="pub-table">`,
		`<th style="text-align:left">Name</th>`,
		`<th style="text-align:right"><strong>Value</strong></th>`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("public render missing %q:\n%s", want, out)
		}
	}
}
