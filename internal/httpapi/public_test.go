package httpapi

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"jotxt/internal/store"
)

func TestRenderPublicBlocksEscapesHTML(t *testing.T) {
	blocks := []store.Block{
		{Type: "text", Text: `<script>alert("x")</script>`},
		{Type: "quote", Text: `<img src=x onerror=alert(1)>`},
		{Type: "code", Text: `<b>not html</b>`, Props: map[string]any{"language": "html"}},
		{Type: "callout", Text: `<svg onload=alert(1)>`, Props: map[string]any{"icon": `<x>`, "title": `<y>`}},
	}
	out := string(renderPublicBlocks(blocks, publicLabelsFor("en")))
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

func TestRenderPublicCodeCopyButton(t *testing.T) {
	blocks := []store.Block{
		{Type: "code", Text: "fmt.Println(\"hi\")", Props: map[string]any{"language": "go"}},
		{Type: "code", Text: "plain text", Props: map[string]any{"language": "  "}},
	}
	cases := []struct {
		lang        string
		copyLabel   string
		copiedText  string
		failedLabel string
	}{
		{"en", "Copy", "Copied", "Copy failed"},
		{"zh-CN", "复制", "已复制", "复制失败"},
		{"zh-TW", "複製", "已複製", "複製失敗"},
		{"ja", "コピー", "コピーしました", "コピーに失敗しました"},
		{"ko", "복사", "복사됨", "복사 실패"},
	}
	for _, tc := range cases {
		t.Run(tc.lang, func(t *testing.T) {
			out := string(renderPublicBlocks(blocks, publicLabelsFor(tc.lang)))
			for _, want := range []string{
				`<div class="pub-code-block"><div class="pub-code-block__bar">`,
				`<span class="pub-code-block__lang">go</span>`,
				`data-copy-code`,
				`data-copied-label="` + tc.copiedText + `"`,
				`data-copy-failed-label="` + tc.failedLabel + `"`,
				`aria-label="` + tc.copyLabel + `"`,
				`<span data-copy-label aria-live="polite">` + tc.copyLabel + `</span>`,
				`<pre class="pub-code"><code data-lang="go">fmt.Println(&#34;hi&#34;)</code></pre>`,
				`<pre class="pub-code"><code data-lang="">plain text</code></pre>`,
			} {
				if !strings.Contains(out, want) {
					t.Fatalf("public code copy markup missing %q:\n%s", want, out)
				}
			}
		})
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
	out := string(renderPublicBlocks(blocks, publicLabelsFor("en")))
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
		Content: template.HTML(renderPublicBlocks([]store.Block{{Type: "text", Text: "hello"}}, publicLabelsFor("en"))),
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
	out := string(renderPublicBlocks(blocks, publicLabelsFor("en")))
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
	out := string(renderPublicBlocks(blocks, publicLabelsFor("en")))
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

func TestPublicTaxonomyAndFilters(t *testing.T) {
	pages := []store.Page{
		{Title: "One", FolderID: "fld_research", Tags: []string{"Reading", "go"}, UpdatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
		{Title: "Two", FolderID: "fld_research", Tags: []string{"reading"}, UpdatedAt: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)},
		{Title: "Three", FolderID: "fld_notes", Tags: []string{"go"}, UpdatedAt: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)},
	}
	folders := []store.Folder{
		{ID: "fld_research", Name: "Research"},
		{ID: "fld_notes", Name: "Notes"},
		{ID: "fld_private", Name: "Private folder with no public notes"},
	}
	taxFolders, taxTags := buildPublicTaxonomy("alice", pages, folders)
	if len(taxFolders) != 2 {
		t.Fatalf("expected two public folders, got %#v", taxFolders)
	}
	if taxFolders[0].Name != "Research" || taxFolders[0].Count != 2 {
		t.Fatalf("unexpected first folder: %#v", taxFolders[0])
	}
	if len(taxTags) != 2 || taxTags[0].Name != "go" || taxTags[0].Count != 2 {
		t.Fatalf("unexpected tags: %#v", taxTags)
	}

	if name, count, ok := markPublicTaxonomy(taxFolders, taxTags, "folder", "fld_research"); !ok || name != "Research" || count != 2 {
		t.Fatalf("folder filter was not marked: %q %d %v", name, count, ok)
	}
	if !taxFolders[0].Active {
		t.Fatal("active folder not flagged")
	}
	if name, count, ok := markPublicTaxonomy(taxFolders, taxTags, "tag", "READING"); !ok || name != "Reading" || count != 2 {
		t.Fatalf("tag filter was not case-insensitive: %q %d %v", name, count, ok)
	}
	if !taxTags[1].Active {
		t.Fatal("active tag not flagged")
	}

	if filtered := filterPublicPages(pages, "folder", "fld_research"); len(filtered) != 2 {
		t.Fatalf("folder filter returned %d pages", len(filtered))
	}
	if filtered := filterPublicPages(pages, "tag", "GO"); len(filtered) != 2 {
		t.Fatalf("tag filter returned %d pages", len(filtered))
	}
	if filtered := filterPublicPages(pages, "tag", "missing"); len(filtered) != 0 {
		t.Fatalf("unknown tag returned %d pages", len(filtered))
	}
}

func TestPublicTaxonomyHandlers(t *testing.T) {
	admin, _ := setupAPI(t)

	status, research := admin.json(http.MethodPost, "/api/folders", map[string]any{"name": "Research"})
	if status != http.StatusCreated {
		t.Fatalf("create folder: %d %v", status, research)
	}
	researchFolder, _ := research["folder"].(map[string]any)
	researchID, _ := researchFolder["id"].(string)

	status, privateFolder := admin.json(http.MethodPost, "/api/folders", map[string]any{"name": "Only private"})
	if status != http.StatusCreated {
		t.Fatalf("create private folder: %d %v", status, privateFolder)
	}
	privateFolderData, _ := privateFolder["folder"].(map[string]any)
	privateFolderID, _ := privateFolderData["id"].(string)

	status, first := admin.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "Public research", "folderId": researchID, "tags": []string{"Reading", "go"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create public page: %d %v", status, first)
	}
	firstID, _ := first["id"].(string)
	status, first = admin.json(http.MethodPatch, "/api/pages/"+firstID, map[string]any{"isPublic": true})
	if status != http.StatusOK {
		t.Fatalf("publish first: %d %v", status, first)
	}
	firstSlug, _ := first["publicSlug"].(string)

	status, second := admin.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "Private note", "folderId": privateFolderID, "tags": []string{"secret"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create private page: %d %v", status, second)
	}

	status, _ = admin.do(http.MethodGet, "/u/admin", nil)
	if status != http.StatusOK {
		t.Fatalf("public profile: %d", status)
	}
	status, _ = admin.do(http.MethodGet, "/u/admin?folder="+url.QueryEscape(researchID), nil)
	if status != http.StatusOK {
		t.Fatalf("folder browse: %d", status)
	}
	status, _ = admin.do(http.MethodGet, "/u/admin?tag=reading", nil)
	if status != http.StatusOK {
		t.Fatalf("tag browse: %d", status)
	}
	status, _ = admin.do(http.MethodGet, "/u/admin?folder="+url.QueryEscape(privateFolderID), nil)
	if status != http.StatusNotFound {
		t.Fatalf("private folder should not be browsable: %d", status)
	}
	status, _ = admin.do(http.MethodGet, "/u/admin?tag=secret", nil)
	if status != http.StatusNotFound {
		t.Fatalf("private tag should not be browsable: %d", status)
	}
	status, _ = admin.do(http.MethodGet, "/u/admin/"+firstSlug, nil)
	if status != http.StatusOK {
		t.Fatalf("public note: %d", status)
	}

	status, apiAll := admin.json(http.MethodGet, "/api/public/admin", nil)
	if status != http.StatusOK {
		t.Fatalf("public API: %d %v", status, apiAll)
	}
	if pages, _ := apiAll["pages"].([]any); len(pages) != 1 {
		t.Fatalf("public API should list one public page: %v", apiAll)
	}
	if folders, _ := apiAll["folders"].([]any); len(folders) != 1 {
		t.Fatalf("public API should list one public folder: %v", apiAll)
	}
	if tags, _ := apiAll["tags"].([]any); len(tags) != 2 {
		t.Fatalf("public API should list two public tags: %v", apiAll)
	}

	status, apiFiltered := admin.json(http.MethodGet, "/api/public/admin?tag=READING", nil)
	if status != http.StatusOK {
		t.Fatalf("public API tag filter: %d %v", status, apiFiltered)
	}
	if apiFiltered["filterName"] != "Reading" {
		t.Fatalf("filter name was not canonicalised: %v", apiFiltered)
	}
	if pages, _ := apiFiltered["pages"].([]any); len(pages) != 1 {
		t.Fatalf("tag filter returned the wrong pages: %v", apiFiltered)
	}
	status, _ = admin.json(http.MethodGet, "/api/public/admin?tag=secret", nil)
	if status != http.StatusNotFound {
		t.Fatalf("private tag API filter should 404: %d", status)
	}
}

func TestPublicTemplateTaxonomyMarkup(t *testing.T) {
	tpl, err := template.ParseFiles("../../web/public.html")
	if err != nil {
		t.Fatal(err)
	}
	view := publicView{
		SiteName: "JOTXT", Lang: "en", Kind: "profile", Username: "alice",
		Title: "Public notes", Labels: publicLabelsFor("en"),
		Folders:    []publicFolder{{ID: "fld_1", Name: "Research", URL: "/u/alice?folder=fld_1", Count: 2, Active: true}},
		Tags:       []publicTag{{Name: "reading", URL: "/u/alice?tag=reading", Count: 2}},
		FilterKind: "folder", FilterName: "Research", FilterCount: 2, FilterClear: "/u/alice",
		Pages: []publicPageCard{{Title: "One", URL: "/u/alice/one", Updated: "2026-12-14"}},
	}
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "public.html", view); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		`class="public-taxonomy"`, `>Folders<`, `>Tags<`, `All notes`,
		`href="/u/alice?folder=fld_1"`, `Research`, `public-taxonomy__count">2</span>`,
		`is-active`, `class="public-filter"`, `Clear filter`, `href="/u/alice/one"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("taxonomy markup missing %q:\n%s", want, out)
		}
	}

	note := publicView{
		SiteName: "JOTXT", Lang: "en", Kind: "note", Username: "alice",
		Title: "A note", Labels: publicLabelsFor("en"),
		NoteFolder: "Research", NoteFolderURL: "/u/alice?folder=fld_1",
		NoteTags: []publicTagLink{{Name: "reading", URL: "/u/alice?tag=reading"}},
	}
	buf.Reset()
	if err := tpl.ExecuteTemplate(&buf, "public.html", note); err != nil {
		t.Fatal(err)
	}
	out = buf.String()
	for _, want := range []string{
		`class="public-note-taxonomy"`, `>Folder<`, `>Tags<`,
		`href="/u/alice?folder=fld_1"`, `href="/u/alice?tag=reading"`, `#reading`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("note taxonomy markup missing %q:\n%s", want, out)
		}
	}
}

func TestRenderPublicDividerStylesAndWebClipCaption(t *testing.T) {
	blocks := []store.Block{
		{Type: "divider", Props: map[string]any{"style": "dots"}},
		{Type: "divider", Props: map[string]any{"style": "dashed"}},
		{Type: "divider", Props: map[string]any{"style": "thick"}},
		{Type: "webclip", Props: map[string]any{
			"html": "<p>Clipped body</p>", "sourceUrl": "https://example.com/post",
			"caption": `<b>Caption</b>`,
		}},
	}
	out := string(renderPublicBlocks(blocks, publicLabelsFor("en")))
	for _, want := range []string{
		`class="pub-divider pub-divider--dots"`,
		`class="pub-divider pub-divider--dashed"`,
		`class="pub-divider pub-divider--thick"`,
		`class="pub-webclip__caption"`, `&lt;b&gt;Caption&lt;/b&gt;`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("public divider/caption missing %q:\n%s", want, out)
		}
	}
}
