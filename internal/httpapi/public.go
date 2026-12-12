package httpapi

import (
	"errors"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"jotxt/internal/htmlsanitize"
	"jotxt/internal/markdown"
	"jotxt/internal/store"
)

type publicPageCard struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	URL     string `json:"url"`
	Icon    string `json:"icon"`
	Preview string `json:"preview"`
	Updated string `json:"updated"`
}

type publicLabels struct {
	PublicNote    string
	PublicNotes   string
	Updated       string
	NoNotes       string
	SignIn        string
	PoweredBy     string
	BackToProfile string
	EmptyNote     string
}

type publicView struct {
	SiteName    string
	Lang        string
	Kind        string
	Username    string
	Title       string
	Description string
	Updated     string
	Content     template.HTML
	Pages       []publicPageCard
	Labels      publicLabels
	Year        int
}

func publicLabelsFor(lang string) publicLabels {
	switch {
	case strings.HasPrefix(lang, "zh-Hant"):
		return publicLabels{"公開筆記", "公開筆記", "更新於", "還沒有公開筆記。", "登入", "由 JOTXT 提供", "返回個人頁面", "這則筆記還沒有內容。"}
	case strings.HasPrefix(lang, "zh"):
		return publicLabels{"公开笔记", "公开笔记", "更新于", "还没有公开笔记。", "登录", "由 JOTXT 提供", "返回个人主页", "这则笔记还没有内容。"}
	case strings.HasPrefix(lang, "ja"):
		return publicLabels{"公開ノート", "公開ノート", "更新", "公開ノートはまだありません。", "ログイン", "JOTXT で公開", "プロフィールに戻る", "このノートはまだ空です。"}
	case strings.HasPrefix(lang, "ko"):
		return publicLabels{"공개 노트", "공개 노트", "업데이트", "아직 공개 노트가 없습니다.", "로그인", "JOTXT 제공", "프로필로 돌아가기", "이 노트는 아직 비어 있습니다."}
	default:
		return publicLabels{"Public note", "Public notes", "Updated", "No public notes yet.", "Sign in", "Powered by JOTXT", "Back to profile", "This note is empty."}
	}
}

func detectLang(r *http.Request) string {
	accept := strings.ToLower(r.Header.Get("Accept-Language"))
	for _, part := range strings.Split(accept, ",") {
		tag := strings.TrimSpace(strings.Split(part, ";")[0])
		switch {
		case strings.HasPrefix(tag, "zh-tw"), strings.HasPrefix(tag, "zh-hk"), strings.HasPrefix(tag, "zh-hant"):
			return "zh-Hant"
		case strings.HasPrefix(tag, "zh"):
			return "zh-Hans"
		case strings.HasPrefix(tag, "ja"):
			return "ja"
		case strings.HasPrefix(tag, "ko"):
			return "ko"
		case strings.HasPrefix(tag, "en"):
			return "en"
		}
	}
	return "en"
}

func publicDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

func (a *API) publicProfileAPI(w http.ResponseWriter, r *http.Request) {
	if !a.publicEnabled(w, r) {
		return
	}
	username := r.PathValue("username")
	u, err := a.Store.GetPublicUser(username)
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "profile not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	pages, err := a.Store.ListPublicPages(username)
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"user": u, "pages": publicCards(username, pages)})
}

func (a *API) publicNoteAPI(w http.ResponseWriter, r *http.Request) {
	if !a.publicEnabled(w, r) {
		return
	}
	page, err := a.Store.GetPublicPage(r.PathValue("username"), r.PathValue("slug"))
	if errors.Is(err, store.ErrNotFound) {
		a.fail(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		a.internal(w, err)
		return
	}
	a.json(w, http.StatusOK, map[string]any{"page": page})
}

func (a *API) publicEnabled(w http.ResponseWriter, r *http.Request) bool {
	site, err := a.Store.GetSiteSettings()
	if err != nil {
		a.internal(w, err)
		return false
	}
	if !site.PublicPagesEnabled {
		a.fail(w, http.StatusNotFound, "page not found")
		return false
	}
	return true
}

func publicCards(username string, pages []store.Page) []publicPageCard {
	out := make([]publicPageCard, 0, len(pages))
	for _, p := range pages {
		out = append(out, publicPageCard{
			Title: p.Title, Slug: p.PublicSlug, URL: "/u/" + username + "/" + p.PublicSlug,
			Icon: p.Icon, Preview: p.Preview, Updated: publicDate(p.UpdatedAt),
		})
	}
	return out
}

func (a *API) publicProfile(w http.ResponseWriter, r *http.Request) {
	site, err := a.Store.GetSiteSettings()
	if err != nil || !site.PublicPagesEnabled {
		http.NotFound(w, r)
		return
	}
	username := r.PathValue("username")
	u, err := a.Store.GetPublicUser(username)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	pages, err := a.Store.ListPublicPages(username)
	if err != nil {
		http.Error(w, "Could not load public notes", http.StatusInternalServerError)
		return
	}
	lang := detectLang(r)
	view := publicView{
		SiteName: site.SiteName, Lang: lang, Kind: "profile", Username: u.Username,
		Title:       "Public notes · @" + u.Username,
		Description: "Public notes by @" + u.Username + " on " + site.SiteName,
		Pages:       publicCards(u.Username, pages), Labels: publicLabelsFor(lang), Year: time.Now().Year(),
	}
	a.renderPublic(w, view)
}

func (a *API) publicNote(w http.ResponseWriter, r *http.Request) {
	site, err := a.Store.GetSiteSettings()
	if err != nil || !site.PublicPagesEnabled {
		http.NotFound(w, r)
		return
	}
	username := r.PathValue("username")
	page, err := a.Store.GetPublicPage(username, r.PathValue("slug"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	u, err := a.Store.GetPublicUser(username)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	lang := detectLang(r)
	content := renderPublicBlocks(page.Blocks)
	if strings.TrimSpace(string(content)) == "" {
		content = template.HTML(`<p class="pub-empty">` + html.EscapeString(publicLabelsFor(lang).EmptyNote) + `</p>`)
	}
	description := page.Preview
	if description == "" {
		description = page.Title
	}
	title := strings.TrimSpace(page.Title)
	if title == "" {
		title = "Untitled"
	}
	view := publicView{
		SiteName: site.SiteName, Lang: lang, Kind: "note", Username: u.Username,
		Title: title, Description: description, Updated: publicDate(page.UpdatedAt),
		Content: content, Labels: publicLabelsFor(lang), Year: time.Now().Year(),
	}
	a.renderPublic(w, view)
}

func (a *API) renderPublic(w http.ResponseWriter, view publicView) {
	if view.Title == "" {
		view.Title = "Public note"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=60")
	if err := a.publicTemplate.ExecuteTemplate(w, "public.html", view); err != nil {
		if a.Log != nil {
			a.Log.Printf("render public page: %v", err)
		}
		http.Error(w, "Could not render page", http.StatusInternalServerError)
	}
}

func propString(props map[string]any, key string) string {
	value, _ := props[key].(string)
	return value
}

func propInt(props map[string]any, key string) int {
	switch value := props[key].(type) {
	case float64:
		return int(value)
	case int:
		return value
	case int64:
		return int(value)
	default:
		return 0
	}
}

func safePublicMedia(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || strings.Contains(value, "..") {
		return ""
	}
	if strings.HasPrefix(value, "/media/") || strings.HasPrefix(value, "/assets/") {
		return value
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}
	return value
}

func renderPublicBlocks(blocks []store.Block) template.HTML {
	var b strings.Builder
	number := 0
	for _, block := range blocks {
		text := markdown.RenderInline(block.Text)
		switch block.Type {
		case "heading1":
			b.WriteString(`<h2 class="pub-h1">` + text + `</h2>`)
		case "heading2":
			b.WriteString(`<h3 class="pub-h2">` + text + `</h3>`)
		case "heading3":
			b.WriteString(`<h4 class="pub-h3">` + text + `</h4>`)
		case "bullet":
			number = 0
			b.WriteString(`<div class="pub-li"><span class="pub-marker">•</span><span>` + text + `</span></div>`)
		case "numbered":
			number++
			b.WriteString(`<div class="pub-li"><span class="pub-marker">` + fmt.Sprintf("%d.", number) + `</span><span>` + text + `</span></div>`)
		case "todo":
			number = 0
			mark := "○"
			class := ""
			if block.Checked {
				mark = "✓"
				class = " is-done"
			}
			b.WriteString(`<div class="pub-li pub-todo` + class + `"><span class="pub-marker">` + mark + `</span><span>` + text + `</span></div>`)
		case "quote":
			number = 0
			b.WriteString(`<blockquote class="pub-quote">` + text + `</blockquote>`)
		case "callout":
			number = 0
			icon, _ := block.Props["icon"].(string)
			title, _ := block.Props["title"].(string)
			b.WriteString(`<aside class="pub-callout"><div class="pub-callout__title">` + html.EscapeString(icon) + ` ` + html.EscapeString(title) + `</div><p>` + text + `</p></aside>`)
		case "code":
			number = 0
			lang, _ := block.Props["language"].(string)
			b.WriteString(`<pre class="pub-code"><code data-lang="` + html.EscapeString(lang) + `">` + html.EscapeString(block.Text) + `</code></pre>`)
		case "webclip":
			number = 0
			raw, _ := block.Props["html"].(string)
			source, _ := block.Props["sourceUrl"].(string)
			safe := htmlsanitize.Fragment(raw, htmlsanitize.Options{BaseURL: source})
			if strings.TrimSpace(safe) == "" {
				if strings.TrimSpace(block.Text) != "" {
					b.WriteString(`<p class="pub-text">` + text + `</p>`)
				}
				break
			}
			b.WriteString(`<figure class="pub-webclip"`)
			styles := make([]string, 0, 2)
			if background, _ := block.Props["background"].(string); background != "" {
				if color := htmlsanitize.SafeColor(background); color != "" {
					styles = append(styles, "background: "+color)
				}
			}
			if foreground, _ := block.Props["color"].(string); foreground != "" {
				if color := htmlsanitize.SafeColor(foreground); color != "" {
					styles = append(styles, "color: "+color)
				}
			}
			if len(styles) > 0 {
				b.WriteString(` style="` + html.EscapeString(strings.Join(styles, "; ")) + `"`)
			}
			b.WriteString(`>`)
			b.WriteString(`<div class="pub-webclip__body">` + safe + `</div>`)
			if source != "" {
				if parsed, err := url.Parse(source); err == nil &&
					(parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
					label := strings.TrimSpace(propString(block.Props, "sourceTitle"))
					if label == "" {
						label = parsed.Host
					}
					b.WriteString(`<figcaption class="pub-webclip__source"><a href="` +
						html.EscapeString(source) + `" target="_blank" rel="noopener noreferrer nofollow">` +
						html.EscapeString(label) + `</a></figcaption>`)
				}
			}
			b.WriteString(`</figure>`)
		case "divider":
			number = 0
			b.WriteString(`<hr class="pub-divider">`)
		case "table":
			number = 0
			if table := markdown.RenderTable(block.Text); table != "" {
				b.WriteString(table)
			} else if strings.TrimSpace(block.Text) != "" {
				b.WriteString(`<p class="pub-text">` + text + `</p>`)
			}
		case "image":
			number = 0
			src := safePublicMedia(propString(block.Props, "src"))
			if src == "" {
				if strings.TrimSpace(block.Text) != "" {
					b.WriteString(`<p class="pub-text">` + text + `</p>`)
				}
				break
			}
			alt := propString(block.Props, "alt")
			b.WriteString(`<figure class="pub-media"><img src="` + html.EscapeString(src) +
				`" alt="` + html.EscapeString(alt) + `" loading="lazy" decoding="async"`)
			if width := propInt(block.Props, "width"); width > 0 {
				b.WriteString(` width="` + fmt.Sprintf("%d", width) + `"`)
			}
			if height := propInt(block.Props, "height"); height > 0 {
				b.WriteString(` height="` + fmt.Sprintf("%d", height) + `"`)
			}
			b.WriteString(`>`)
			if strings.TrimSpace(block.Text) != "" {
				b.WriteString(`<figcaption>` + text + `</figcaption>`)
			}
			b.WriteString(`</figure>`)
		case "video":
			number = 0
			src := safePublicMedia(propString(block.Props, "src"))
			if src == "" {
				if strings.TrimSpace(block.Text) != "" {
					b.WriteString(`<p class="pub-text">` + text + `</p>`)
				}
				break
			}
			b.WriteString(`<figure class="pub-media"><video controls preload="metadata" src="` +
				html.EscapeString(src) + `"`)
			if poster := safePublicMedia(propString(block.Props, "poster")); poster != "" {
				b.WriteString(` poster="` + html.EscapeString(poster) + `"`)
			}
			b.WriteString(`></video>`)
			if strings.TrimSpace(block.Text) != "" {
				b.WriteString(`<figcaption>` + text + `</figcaption>`)
			}
			b.WriteString(`</figure>`)
		default:
			number = 0
			if strings.TrimSpace(block.Text) != "" {
				b.WriteString(`<p class="pub-text">` + text + `</p>`)
			}
		}
	}
	return template.HTML(b.String())
}
