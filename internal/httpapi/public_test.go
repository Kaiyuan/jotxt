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
