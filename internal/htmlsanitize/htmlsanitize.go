// Package htmlsanitize reduces untrusted web-clip HTML to a safe, self-contained
// fragment. It keeps semantic markup and a conservative subset of inline styles
// so a saved clip still resembles the page it came from.
package htmlsanitize

import (
	"html"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/atom"

	xhtml "golang.org/x/net/html"
)

// DefaultMaxLen caps a sanitized fragment at 300 KB.
const DefaultMaxLen = 300000

// Options controls fragment sanitization.
type Options struct {
	// BaseURL resolves relative links and image sources.
	BaseURL string
	// MaxLen caps the output size. Zero uses DefaultMaxLen.
	MaxLen int
}

var allowedTags = map[string]bool{
	"a": true, "abbr": true, "address": true, "article": true, "b": true,
	"blockquote": true, "br": true, "caption": true, "cite": true, "code": true,
	"col": true, "colgroup": true, "dd": true, "del": true, "details": true,
	"dfn": true, "div": true, "dl": true, "dt": true, "em": true,
	"figcaption": true, "figure": true, "footer": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "header": true, "hr": true,
	"i": true, "img": true, "ins": true, "kbd": true, "li": true, "main": true,
	"mark": true, "ol": true, "p": true, "pre": true, "q": true, "s": true,
	"samp": true, "section": true, "small": true, "span": true, "strong": true,
	"sub": true, "summary": true, "sup": true, "table": true, "tbody": true,
	"td": true, "tfoot": true, "th": true, "thead": true, "time": true,
	"tr": true, "u": true, "ul": true, "var": true, "wbr": true,
}

var dropTags = map[string]bool{
	"applet": true, "audio": true, "base": true, "blink": true, "button": true,
	"canvas": true, "dialog": true, "embed": true, "fieldset": true,
	"form": true, "frame": true, "frameset": true, "head": true, "html": true,
	"iframe": true, "input": true, "label": true, "legend": true, "link": true,
	"map": true, "marquee": true, "math": true, "meta": true, "noscript": true,
	"object": true, "optgroup": true, "option": true, "param": true,
	"portal": true, "script": true, "select": true, "slot": true,
	"source": true, "style": true, "svg": true, "template": true,
	"textarea": true, "title": true, "track": true, "video": true,
}

var allowedStyles = map[string]bool{
	"background-color": true, "border": true, "border-bottom": true,
	"border-bottom-color": true, "border-bottom-style": true,
	"border-bottom-width": true, "border-collapse": true, "border-color": true,
	"border-left": true, "border-left-color": true, "border-left-style": true,
	"border-left-width": true, "border-radius": true, "border-right": true,
	"border-right-color": true, "border-right-style": true,
	"border-right-width": true, "border-spacing": true, "border-style": true,
	"border-top": true, "border-top-color": true, "border-top-style": true,
	"border-top-width": true, "border-width": true, "caption-side": true,
	"clear": true, "color": true, "font-family": true, "font-size": true,
	"font-stretch": true, "font-style": true, "font-variant": true,
	"font-weight": true, "height": true, "hyphens": true, "letter-spacing": true,
	"line-height": true, "list-style-position": true, "list-style-type": true,
	"margin": true, "margin-bottom": true, "margin-left": true,
	"margin-right": true, "margin-top": true, "max-height": true,
	"max-width": true, "min-height": true, "min-width": true,
	"overflow-wrap": true, "padding": true, "padding-bottom": true,
	"padding-left": true, "padding-right": true, "padding-top": true,
	"table-layout": true, "text-align": true, "text-indent": true,
	"text-decoration": true, "text-decoration-color": true,
	"text-decoration-line": true, "text-decoration-style": true,
	"text-transform": true, "vertical-align": true, "white-space": true,
	"width": true, "word-break": true, "word-spacing": true,
}

type sanitizer struct {
	base string
	out  strings.Builder
	max  int
	full bool
}

// Fragment parses, sanitizes, and serializes an HTML fragment.
func Fragment(input string, opts Options) string {
	if strings.TrimSpace(input) == "" {
		return ""
	}
	max := opts.MaxLen
	if max <= 0 {
		max = DefaultMaxLen
	}
	base := strings.TrimSpace(opts.BaseURL)
	context := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := xhtml.ParseFragment(strings.NewReader(input), context)
	if err != nil {
		return ""
	}
	s := &sanitizer{base: base, max: max}
	for _, node := range nodes {
		s.writeNode(node)
		if s.full {
			break
		}
	}
	return strings.TrimSpace(s.out.String())
}

func (s *sanitizer) add(value string) {
	if value == "" || s.full {
		return
	}
	remaining := s.max - s.out.Len()
	if remaining <= 0 {
		s.full = true
		return
	}
	if len(value) > remaining {
		value = truncateUTF8(value, remaining)
		s.full = true
	}
	s.out.WriteString(value)
}

func (s *sanitizer) writeChildren(n *xhtml.Node) {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		s.writeNode(child)
		if s.full {
			return
		}
	}
}

func (s *sanitizer) writeNode(n *xhtml.Node) {
	if s.full {
		return
	}
	switch n.Type {
	case xhtml.TextNode:
		s.add(html.EscapeString(cleanText(n.Data)))
	case xhtml.ElementNode:
		tag := strings.ToLower(n.Data)
		if dropTags[tag] {
			return
		}
		if tag == "img" {
			s.writeImage(n)
			return
		}
		if !allowedTags[tag] {
			s.writeChildren(n)
			return
		}
		if tag == "br" {
			s.add("<br>")
			return
		}
		if tag == "wbr" {
			s.add("<wbr>")
			return
		}
		s.add("<" + tag)
		s.writeAttrs(n, tag)
		s.add(">")
		if tag == "hr" || tag == "col" {
			return
		}
		s.writeChildren(n)
		s.add("</" + tag + ">")
	}
}

func (s *sanitizer) writeAttrs(n *xhtml.Node, tag string) {
	if raw, ok := attr(n, "style"); ok {
		if style := sanitizeStyle(raw); style != "" {
			s.add(` style="` + html.EscapeString(style) + `"`)
		}
	}
	if title, ok := attr(n, "title"); ok {
		s.add(` title="` + html.EscapeString(shortText(title, 300)) + `"`)
	}
	switch tag {
	case "a":
		if href, ok := attr(n, "href"); ok {
			if safe := safeURL(href, s.base, false); safe != "" {
				s.add(` href="` + html.EscapeString(safe) + `"`)
				s.add(` target="_blank" rel="noopener noreferrer nofollow"`)
			}
		}
	case "blockquote":
		if cite, ok := attr(n, "cite"); ok {
			if safe := safeURL(cite, s.base, false); safe != "" {
				s.add(` cite="` + html.EscapeString(safe) + `"`)
			}
		}
	case "td", "th":
		if span, ok := attrInt(n, "colspan", 1, 100); ok {
			s.add(` colspan="` + itoa(span) + `"`)
		}
		if span, ok := attrInt(n, "rowspan", 1, 100); ok {
			s.add(` rowspan="` + itoa(span) + `"`)
		}
	case "ol":
		if start, ok := attrInt(n, "start", -100000, 100000); ok {
			s.add(` start="` + itoa(start) + `"`)
		}
		if kind, ok := attr(n, "type"); ok && len(kind) == 1 {
			s.add(` type="` + html.EscapeString(kind) + `"`)
		}
	case "li":
		if value, ok := attrInt(n, "value", -100000, 100000); ok {
			s.add(` value="` + itoa(value) + `"`)
		}
	case "col", "colgroup":
		if span, ok := attrInt(n, "span", 1, 100); ok {
			s.add(` span="` + itoa(span) + `"`)
		}
	case "time":
		if value, ok := attr(n, "datetime"); ok {
			s.add(` datetime="` + html.EscapeString(shortText(value, 80)) + `"`)
		}
	case "details":
		if _, ok := attr(n, "open"); ok {
			s.add(" open")
		}
	}
}

func (s *sanitizer) writeImage(n *xhtml.Node) {
	raw, _ := attr(n, "src")
	if raw == "" {
		raw, _ = attr(n, "data-src")
	}
	if raw == "" {
		raw, _ = attr(n, "data-original")
	}
	src := safeURL(raw, s.base, true)
	if src == "" {
		return
	}
	s.add(`<img src="` + html.EscapeString(src) + `"`)
	if alt, ok := attr(n, "alt"); ok {
		s.add(` alt="` + html.EscapeString(shortText(alt, 500)) + `"`)
	} else {
		s.add(` alt=""`)
	}
	if width, ok := attrInt(n, "width", 1, 2000); ok {
		s.add(` width="` + itoa(width) + `"`)
	}
	if height, ok := attrInt(n, "height", 1, 2000); ok {
		s.add(` height="` + itoa(height) + `"`)
	}
	if raw, ok := attr(n, "style"); ok {
		if style := sanitizeStyle(raw); style != "" {
			s.add(` style="` + html.EscapeString(style) + `"`)
		}
	}
	s.add(` loading="lazy" decoding="async" referrerpolicy="no-referrer">`)
}

func attr(n *xhtml.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val, true
		}
	}
	return "", false
}

func attrInt(n *xhtml.Node, name string, min, max int) (int, bool) {
	raw, ok := attr(n, name)
	if !ok {
		return 0, false
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	sign := 1
	if strings.HasPrefix(raw, "-") {
		sign = -1
		raw = raw[1:]
	}
	value := 0
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, false
		}
		value = value*10 + int(r-'0')
		if value > 1000000 {
			return 0, false
		}
	}
	value *= sign
	if value < min || value > max {
		return 0, false
	}
	return value, true
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	neg := value < 0
	if neg {
		value = -value
	}
	var buf [24]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func shortText(value string, max int) string {
	value = cleanText(value)
	if len(value) <= max {
		return value
	}
	return truncateUTF8(value, max)
}

func cleanText(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		switch {
		case r == 0:
			continue
		case r == '\u200b' || r == '\u200c' || r == '\u200d' || r == '\ufeff':
			continue
		case r == '\r':
			b.WriteByte(' ')
		case r == '\u00a0':
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func truncateUTF8(value string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(value) <= max {
		return value
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}

// SafeColor returns a conservative CSS color value, or an empty string.
func SafeColor(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" || len(value) > 64 {
		return ""
	}
	if strings.HasPrefix(value, "#") {
		for _, r := range value[1:] {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
				return ""
			}
		}
		switch len(value) {
		case 4, 5, 7, 9:
			return value
		}
		return ""
	}
	if strings.HasPrefix(value, "rgb(") || strings.HasPrefix(value, "rgba(") ||
		strings.HasPrefix(value, "hsl(") || strings.HasPrefix(value, "hsla(") {
		if !strings.HasSuffix(value, ")") || strings.Contains(value, "url") {
			return ""
		}
		for _, r := range value {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
				r == '(' || r == ')' || r == ',' || r == '.' || r == '%' ||
				r == ' ' || r == '/' || r == '+' || r == '-' {
				continue
			}
			return ""
		}
		return value
	}
	for _, r := range value {
		if r < 'a' || r > 'z' {
			return ""
		}
	}
	return value
}

func safeURL(raw, base string, image bool) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, raw)
	lower := strings.ToLower(raw)
	for _, bad := range []string{"javascript:", "vbscript:", "data:text/html", "data:image/svg"} {
		if strings.HasPrefix(lower, bad) {
			return ""
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if !parsed.IsAbs() && base != "" {
		if baseURL, baseErr := url.Parse(base); baseErr == nil {
			parsed = baseURL.ResolveReference(parsed)
		}
	}
	parsed.User = nil
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
		return parsed.String()
	case "mailto":
		if !image {
			return parsed.String()
		}
	case "data":
		if !image {
			return ""
		}
		opaque := strings.ToLower(parsed.Opaque)
		for _, prefix := range []string{
			"image/png;", "image/jpeg;", "image/gif;", "image/webp;", "image/avif;",
		} {
			if strings.HasPrefix(opaque, prefix) && len(raw) <= 200000 {
				return raw
			}
		}
	}
	return ""
}

func sanitizeStyle(raw string) string {
	declarations := splitDeclarations(raw)
	out := make([]string, 0, len(declarations))
	size := 0
	for _, declaration := range declarations {
		colon := strings.IndexByte(declaration, ':')
		if colon <= 0 {
			continue
		}
		property := strings.ToLower(strings.TrimSpace(declaration[:colon]))
		if !allowedStyles[property] {
			continue
		}
		value := strings.TrimSpace(declaration[colon+1:])
		value = strings.Join(strings.Fields(value), " ")
		if value == "" || len(value) > 240 || !safeCSSValue(value) {
			continue
		}
		item := property + ": " + value
		if size+len(item)+2 > 4000 {
			break
		}
		out = append(out, item)
		size += len(item) + 2
	}
	return strings.Join(out, "; ")
}

func splitDeclarations(raw string) []string {
	out := make([]string, 0, 8)
	start := 0
	var quote byte
	depth := 0
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if quote != 0 {
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ';':
			if depth == 0 {
				out = append(out, raw[start:i])
				start = i + 1
			}
		}
	}
	if start < len(raw) {
		out = append(out, raw[start:])
	}
	return out
}

func safeCSSValue(value string) bool {
	lower := strings.ToLower(value)
	if strings.ContainsAny(value, "<>\\@{};") {
		return false
	}
	for _, bad := range []string{
		"url(", "expression", "javascript:", "vbscript:", "behavior",
		"-moz-binding", "/*", "*/",
	} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return true
}
