// Package markdown renders the inline Markdown subset used by note blocks.
// It is intentionally small: notes store Markdown source, and both the editor
// and public pages render the same subset (bold, italic, strike, code, links,
// images, escapes). Raw HTML is always escaped.
package markdown

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

type inlineRenderer struct {
	tokens []string
}

var (
	linkPattern      = regexp.MustCompile(`(!?)\[([^\]]*)\]\(\s*([^\s)]+)(?:\s+"([^"]*)")?\s*\)`)
	autolinkPattern  = regexp.MustCompile(`<((?:https?://|mailto:)[^>\s]+)>`)
	boldItalic       = regexp.MustCompile(`\*\*\*([^*\n]+?)\*\*\*`)
	boldStar         = regexp.MustCompile(`\*\*([^*\n]+?)\*\*`)
	boldUnderscore   = regexp.MustCompile(`__([^_\n]+?)__`)
	strikePattern    = regexp.MustCompile(`~~([^~\n]+?)~~`)
	italicStar       = regexp.MustCompile(`(^|[^\w*])\*([^*\s\n][^*\n]*?)\*`)
	italicUnderscore = regexp.MustCompile(`(^|[^\w_])_([^_\s\n][^_\n]*?)_`)
)

// RenderInline converts inline Markdown to safe HTML. It never passes raw HTML
// through; every text segment is escaped.
func RenderInline(input string) string {
	renderer := &inlineRenderer{}
	text := strings.ReplaceAll(input, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.ReplaceAll(text, "\uE000", "\\uE000")
	text = strings.ReplaceAll(text, "\uE001", "\\uE001")
	text = renderer.protectEscapes(text)
	text = renderer.protectCode(text)
	text = renderer.protectLinks(text)
	text = renderer.protectAutolinks(text)
	text = html.EscapeString(text)
	text = emphasize(text)
	text = strings.ReplaceAll(text, "\n", "<br>")
	return renderer.restore(text)
}

func (r *inlineRenderer) token(value string) string {
	r.tokens = append(r.tokens, value)
	return fmt.Sprintf("\uE000J%dJ\uE001", len(r.tokens)-1)
}

func (r *inlineRenderer) restore(text string) string {
	for i, token := range r.tokens {
		text = strings.ReplaceAll(text, fmt.Sprintf("\uE000J%dJ\uE001", i), token)
	}
	return text
}

var escapable = "\\`*_{}[]()#+-.!~|>"

func (r *inlineRenderer) protectEscapes(text string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) && strings.ContainsRune(escapable, rune(text[i+1])) {
			out.WriteString(r.token(html.EscapeString(string(text[i+1]))))
			i += 2
			continue
		}
		out.WriteByte(text[i])
		i++
	}
	return out.String()
}

func (r *inlineRenderer) protectCode(text string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '`' {
			out.WriteByte(text[i])
			i++
			continue
		}
		run := 1
		for i+run < len(text) && text[i+run] == '`' {
			run++
		}
		fence := strings.Repeat("`", run)
		closeIndex := strings.Index(text[i+run:], fence)
		if closeIndex < 0 {
			out.WriteString(fence)
			i += run
			continue
		}
		closeIndex += i + run
		content := strings.ReplaceAll(text[i+run:closeIndex], "\n", " ")
		if strings.HasPrefix(content, " ") && strings.HasSuffix(content, " ") && strings.TrimSpace(content) != "" {
			content = content[1 : len(content)-1]
		}
		out.WriteString(r.token("<code>" + html.EscapeString(content) + "</code>"))
		i = closeIndex + run
	}
	return out.String()
}

func (r *inlineRenderer) protectLinks(text string) string {
	return linkPattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := linkPattern.FindStringSubmatch(match)
		if parts == nil {
			return r.token(html.EscapeString(match))
		}
		safe := SafeLink(parts[3])
		if safe == "" {
			return r.token(html.EscapeString(match))
		}
		if parts[1] == "!" {
			return r.token(`<img src="` + html.EscapeString(safe) + `" alt="` +
				html.EscapeString(parts[2]) + `" loading="lazy" decoding="async">`)
		}
		return r.token(`<a href="` + html.EscapeString(safe) +
			`" target="_blank" rel="noopener noreferrer nofollow">` +
			emphasize(html.EscapeString(parts[2])) + `</a>`)
	})
}

func (r *inlineRenderer) protectAutolinks(text string) string {
	return autolinkPattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := autolinkPattern.FindStringSubmatch(match)
		if parts == nil {
			return r.token(html.EscapeString(match))
		}
		safe := SafeLink(parts[1])
		if safe == "" {
			return r.token(html.EscapeString(match))
		}
		return r.token(`<a href="` + html.EscapeString(safe) +
			`" target="_blank" rel="noopener noreferrer nofollow">` +
			html.EscapeString(parts[1]) + `</a>`)
	})
}

func emphasize(text string) string {
	text = boldItalic.ReplaceAllString(text, "<strong><em>$1</em></strong>")
	text = boldStar.ReplaceAllString(text, "<strong>$1</strong>")
	text = boldUnderscore.ReplaceAllString(text, "<strong>$1</strong>")
	text = strikePattern.ReplaceAllString(text, "<del>$1</del>")
	text = italicStar.ReplaceAllString(text, "$1<em>$2</em>")
	text = italicUnderscore.ReplaceAllString(text, "$1<em>$2</em>")
	return text
}

// SafeLink returns an allowed URL or an empty string.
func SafeLink(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	lower := strings.ToLower(value)
	for _, prefix := range []string{"https://", "http://", "mailto:"} {
		if strings.HasPrefix(lower, prefix) {
			return value
		}
	}
	for _, prefix := range []string{"/", "./", "../", "#"} {
		if strings.HasPrefix(value, prefix) {
			return value
		}
	}
	return ""
}
