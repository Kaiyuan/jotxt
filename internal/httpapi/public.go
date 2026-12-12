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
	Language      string
	ThemeLight    string
	ThemeDark     string
	Untitled      string
}

type publicLanguageOption struct {
	ID       string
	Label    string
	Selected bool
}

type publicView struct {
	SiteName    string
	Lang        string
	LangID      string
	Languages   []publicLanguageOption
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

var publicLanguages = []struct {
	ID       string
	Label    string
	HTMLLang string
}{
	{"en", "English", "en"},
	{"zh-CN", "简体中文", "zh-Hans"},
	{"zh-TW", "繁體中文", "zh-Hant"},
	{"ja", "日本語", "ja"},
	{"ko", "한국어", "ko"},
}

func normalizePublicLang(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	switch {
	case v == "en" || strings.HasPrefix(v, "en-"):
		return "en"
	case v == "zh" || v == "zh-sg" || strings.HasPrefix(v, "zh-cn") || strings.HasPrefix(v, "zh-hans"):
		return "zh-CN"
	case strings.HasPrefix(v, "zh-tw"), strings.HasPrefix(v, "zh-hk"),
		strings.HasPrefix(v, "zh-mo"), strings.HasPrefix(v, "zh-hant"):
		return "zh-TW"
	case v == "ja" || strings.HasPrefix(v, "ja-"):
		return "ja"
	case v == "ko" || strings.HasPrefix(v, "ko-"):
		return "ko"
	}
	return ""
}

func publicHTMLLang(lang string) string {
	for _, item := range publicLanguages {
		if item.ID == lang {
			return item.HTMLLang
		}
	}
	return "en"
}

func publicLanguageOptions(selected string) []publicLanguageOption {
	out := make([]publicLanguageOption, 0, len(publicLanguages))
	for _, item := range publicLanguages {
		out = append(out, publicLanguageOption{ID: item.ID, Label: item.Label, Selected: item.ID == selected})
	}
	return out
}

func publicLabelsFor(lang string) publicLabels {
	switch lang {
	case "zh-TW":
		return publicLabels{
			PublicNote: "公開筆記", PublicNotes: "公開筆記", Updated: "更新於",
			NoNotes: "還沒有公開筆記。", SignIn: "登入", PoweredBy: "由 JOTXT 提供",
			BackToProfile: "返回個人頁面", EmptyNote: "這則筆記還沒有內容。",
			Language: "語言", ThemeLight: "切換到亮色模式", ThemeDark: "切換到暗色模式",
			Untitled: "無標題",
		}
	case "zh-CN":
		return publicLabels{
			PublicNote: "公开笔记", PublicNotes: "公开笔记", Updated: "更新于",
			NoNotes: "还没有公开笔记。", SignIn: "登录", PoweredBy: "由 JOTXT 提供",
			BackToProfile: "返回个人主页", EmptyNote: "这则笔记还没有内容。",
			Language: "语言", ThemeLight: "切换到亮色模式", ThemeDark: "切换到暗色模式",
			Untitled: "无标题",
		}
	case "ja":
		return publicLabels{
			PublicNote: "公開ノート", PublicNotes: "公開ノート", Updated: "更新",
			NoNotes: "公開ノートはまだありません。", SignIn: "ログイン", PoweredBy: "JOTXT で公開",
			BackToProfile: "プロフィールに戻る", EmptyNote: "このノートはまだ空です。",
			Language: "言語", ThemeLight: "ライトモードに切り替え", ThemeDark: "ダークモードに切り替え",
			Untitled: "無題",
		}
	case "ko":
		return publicLabels{
			PublicNote: "공개 노트", PublicNotes: "공개 노트", Updated: "업데이트",
			NoNotes: "아직 공개 노트가 없습니다.", SignIn: "로그인", PoweredBy: "JOTXT 제공",
			BackToProfile: "프로필로 돌아가기", EmptyNote: "이 노트는 아직 비어 있습니다.",
			Language: "언어", ThemeLight: "라이트 모드로 전환", ThemeDark: "다크 모드로 전환",
			Untitled: "제목 없음",
		}
	default:
		return publicLabels{
			PublicNote: "Public note", PublicNotes: "Public notes", Updated: "Updated",
			NoNotes: "No public notes yet.", SignIn: "Sign in", PoweredBy: "Powered by JOTXT",
			BackToProfile: "Back to profile", EmptyNote: "This note is empty.",
			Language: "Language", ThemeLight: "Switch to light mode", ThemeDark: "Switch to dark mode",
			Untitled: "Untitled",
		}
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

func detectPublicLang(r *http.Request) string {
	if lang := normalizePublicLang(r.URL.Query().Get("lang")); lang != "" {
		return lang
	}
	if cookie, err := r.Cookie("jotxt_lang"); err == nil {
		if lang := normalizePublicLang(cookie.Value); lang != "" {
			return lang
		}
	}
	if lang := normalizePublicLang(detectLang(r)); lang != "" {
		return lang
	}
	return "en"
}

func setPublicLangCookie(w http.ResponseWriter, r *http.Request) {
	lang := normalizePublicLang(r.URL.Query().Get("lang"))
	if lang == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "jotxt_lang",
		Value:    lang,
		Path:     "/",
		MaxAge:   31536000,
		SameSite: http.SameSiteLaxMode,
	})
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
	lang := detectPublicLang(r)
	setPublicLangCookie(w, r)
	labels := publicLabelsFor(lang)
	view := publicView{
		SiteName: site.SiteName, Lang: publicHTMLLang(lang), LangID: lang,
		Languages: publicLanguageOptions(lang),
		Kind:      "profile", Username: u.Username,
		Title:       labels.PublicNotes + " · @" + u.Username,
		Description: "Public notes by @" + u.Username + " on " + site.SiteName,
		Pages:       publicCards(u.Username, pages), Labels: labels, Year: time.Now().Year(),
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
	lang := detectPublicLang(r)
	setPublicLangCookie(w, r)
	labels := publicLabelsFor(lang)
	content := renderPublicBlocks(page.Blocks)
	if strings.TrimSpace(string(content)) == "" {
		content = template.HTML(`<p class="pub-empty">` + html.EscapeString(labels.EmptyNote) + `</p>`)
	}
	description := page.Preview
	if description == "" {
		description = page.Title
	}
	title := strings.TrimSpace(page.Title)
	if title == "" {
		title = labels.Untitled
	}
	view := publicView{
		SiteName: site.SiteName, Lang: publicHTMLLang(lang), LangID: lang,
		Languages: publicLanguageOptions(lang),
		Kind:      "note", Username: u.Username,
		Title: title, Description: description, Updated: publicDate(page.UpdatedAt),
		Content: content, Labels: labels, Year: time.Now().Year(),
	}
	a.renderPublic(w, view)
}

func (a *API) renderPublic(w http.ResponseWriter, view publicView) {
	if view.Title == "" {
		view.Title = view.Labels.PublicNote
	}
	if view.Title == "" {
		view.Title = "Public note"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("Vary", "Accept-Language, Cookie")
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
