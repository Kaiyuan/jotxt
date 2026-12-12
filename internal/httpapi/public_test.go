package httpapi

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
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

func TestNormalizePublicLang(t *testing.T) {
	cases := map[string]string{
		"en": "en", "en-US": "en", "zh": "zh-CN", "zh-CN": "zh-CN",
		"zh-Hans": "zh-CN", "zh-TW": "zh-TW", "zh-HK": "zh-TW",
		"zh-Hant": "zh-TW", "ja": "ja", "ja-JP": "ja", "ko-KR": "ko",
		"fr": "", "": "",
	}
	for input, want := range cases {
		if got := normalizePublicLang(input); got != want {
			t.Errorf("normalizePublicLang(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDetectPublicLang(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/u/alice?lang=zh-TW", nil)
	if got := detectPublicLang(req); got != "zh-TW" {
		t.Fatalf("query language: got %q", got)
	}
	req = httptest.NewRequest(http.MethodGet, "/u/alice", nil)
	req.Header.Set("Accept-Language", "ja-JP,ja;q=0.9,en;q=0.5")
	if got := detectPublicLang(req); got != "ja" {
		t.Fatalf("accept-language: got %q", got)
	}
	req = httptest.NewRequest(http.MethodGet, "/u/alice", nil)
	req.Header.Set("Accept-Language", "ja")
	req.AddCookie(&http.Cookie{Name: "jotxt_lang", Value: "ko"})
	if got := detectPublicLang(req); got != "ko" {
		t.Fatalf("cookie should win over accept-language: got %q", got)
	}
}

func TestPublicPageLanguageAndThemeControls(t *testing.T) {
	admin, _ := setupAPI(t)
	status, page := admin.json(http.MethodPost, "/api/pages", map[string]any{"title": "Public page"})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	id, _ := page["id"].(string)
	status, updated := admin.json(http.MethodPatch, "/api/pages/"+id, map[string]any{"isPublic": true})
	if status != http.StatusOK {
		t.Fatalf("publish page: %d %v", status, updated)
	}
	slug, _ := updated["publicSlug"].(string)
	if slug == "" {
		t.Fatalf("missing public slug: %v", updated)
	}

	// The test server uses a minimal template stub; check the handler's cookie
	// and status here, then render the real public template directly.
	req, err := http.NewRequest(http.MethodGet, admin.base+"/u/admin/"+slug+"?lang=ja", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := admin.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("public page: %d", res.StatusCode)
	}
	if cookie := res.Header.Get("Set-Cookie"); !strings.Contains(cookie, "jotxt_lang=ja") {
		t.Fatalf("language cookie missing: %q", cookie)
	}

	tpl, err := template.ParseFiles("../../web/public.html")
	if err != nil {
		t.Fatal(err)
	}
	view := publicView{
		SiteName: "JOTXT", Lang: "ja", LangID: "ja",
		Languages: publicLanguageOptions("ja"), Kind: "note", Username: "alice",
		Title: "Test note", Labels: publicLabelsFor("ja"),
	}
	var rendered bytes.Buffer
	if err := tpl.ExecuteTemplate(&rendered, "public.html", view); err != nil {
		t.Fatal(err)
	}
	html := rendered.String()
	for _, want := range []string{
		`lang="ja"`,
		`公開ノート`,
		`class="public-brand" href="/u/alice"`,
		`id="publicLang"`,
		`<option value="ja" selected>`,
		`data-theme-toggle`,
		`/js/public.js`,
		`data-label-light="ライトモードに切り替え"`,
		`data-label-dark="ダークモードに切り替え"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("public template missing %q", want)
		}
	}
}
