package httpapi

import (
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"jotxt/internal/store"
)

type markdownDocument struct {
	Title  string
	Folder string
	Icon   string
	Cover  string
	Tags   []string
	Body   string
}

var (
	markdownHeadingPattern = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	markdownClosingHashes  = regexp.MustCompile(`\s+#+$`)
	markdownTodoPattern    = regexp.MustCompile(`^\s*[-*+]\s+\[([ xX])\]\s+(.*)$`)
	markdownBulletPattern  = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	markdownNumberPattern  = regexp.MustCompile(`^\s*\d{1,9}[.)]\s+(.*)$`)
	markdownImagePattern   = regexp.MustCompile(`^\s*!\[([^\]]*)\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)\s*$`)
	markdownTableSep       = regexp.MustCompile(`^:?-{3,}:?$`)
	markdownSetextOne      = regexp.MustCompile(`^=+\s*$`)
	markdownSetextTwo      = regexp.MustCompile(`^-{3,}\s*$`)
	markdownDivider        = regexp.MustCompile(`^\s{0,3}((\*\s*){3,}|(-\s*){3,}|(_\s*){3,})\s*$`)
)

func parseMarkdownDocument(rel string, data []byte) markdownDocument {
	src := strings.TrimPrefix(strings.ToValidUTF8(string(data), ""), "\ufeff")
	meta, body := parseMarkdownFrontMatter(src)
	heading, headingLine := firstMarkdownHeading(body)

	title := strings.TrimSpace(meta.Title)
	if title == "" {
		title = heading
	}
	if title == "" {
		title = filenameTitle(rel)
	}
	if heading != "" && headingLine >= 0 && strings.EqualFold(heading, title) {
		body = removeMarkdownLine(body, headingLine)
	}
	if title == "" {
		title = "Untitled"
	}
	folder := strings.TrimSpace(meta.Folder)
	if folder == "" {
		folder = archiveFolder(rel)
	}
	meta.Title = title
	meta.Folder = folder
	meta.Body = body
	return meta
}

func parseMarkdownFrontMatter(src string) (markdownDocument, string) {
	var meta markdownDocument
	src = strings.TrimPrefix(src, "\ufeff")
	lines := strings.Split(src, "\n")
	if len(lines) < 2 || strings.TrimSpace(strings.TrimSuffix(lines[0], "\r")) != "---" {
		return meta, src
	}
	closing := -1
	for i := 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(strings.TrimSuffix(lines[i], "\r"))
		if trimmed == "---" || trimmed == "..." {
			closing = i
			break
		}
	}
	if closing < 0 {
		return meta, src
	}

	current := ""
	var blockTags []string
	flushTags := func() {
		if current != "tags" && current != "tag" {
			return
		}
		for _, tag := range blockTags {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				meta.Tags = append(meta.Tags, tag)
			}
		}
		blockTags = nil
	}

	for _, raw := range lines[1:closing] {
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") && (current == "tags" || current == "tag") {
			blockTags = append(blockTags, unquoteYAML(strings.TrimSpace(trimmed[2:])))
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			continue
		}
		colon := strings.Index(line, ":")
		if colon <= 0 {
			continue
		}
		flushTags()
		key := strings.ToLower(strings.TrimSpace(line[:colon]))
		value := strings.TrimSpace(line[colon+1:])
		current = key
		switch key {
		case "title":
			if meta.Title == "" {
				meta.Title = unquoteYAML(value)
			}
		case "icon":
			if meta.Icon == "" {
				meta.Icon = unquoteYAML(value)
			}
		case "cover", "jotxt_cover":
			if meta.Cover == "" {
				meta.Cover = unquoteYAML(value)
			}
		case "folder", "jotxt_folder":
			if meta.Folder == "" {
				meta.Folder = unquoteYAML(value)
			}
		case "tags", "tag":
			meta.Tags = append(meta.Tags, parseYAMLList(value)...)
		}
	}
	flushTags()
	return meta, strings.Join(lines[closing+1:], "\n")
}

func unquoteYAML(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		if unquoted, err := strconv.Unquote(value); err == nil {
			return unquoted
		}
		return strings.ReplaceAll(value[1:len(value)-1], `\"`, `"`)
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	}
	return value
}

func parseYAMLList(value string) []string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = value[1 : len(value)-1]
	}
	if value == "" {
		return nil
	}
	var out []string
	var current strings.Builder
	var quote rune
	for _, r := range value {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			current.WriteRune(r)
			continue
		}
		switch r {
		case '\'', '"':
			quote = r
			current.WriteRune(r)
		case ',':
			if tag := strings.TrimSpace(unquoteYAML(current.String())); tag != "" {
				out = append(out, tag)
			}
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	if tag := strings.TrimSpace(unquoteYAML(current.String())); tag != "" {
		out = append(out, tag)
	}
	return out
}

func firstMarkdownHeading(body string) (string, int) {
	for i, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(line[2:]), i
		}
		return "", -1
	}
	return "", -1
}

func removeMarkdownLine(body string, index int) string {
	lines := strings.Split(body, "\n")
	if index < 0 || index >= len(lines) {
		return body
	}
	lines = append(lines[:index], lines[index+1:]...)
	return strings.Join(lines, "\n")
}

func filenameTitle(rel string) string {
	base := path.Base(rel)
	title := strings.TrimSuffix(base, path.Ext(base))
	title = strings.TrimSpace(title)
	if title == "" {
		return "Untitled"
	}
	return title
}

func archiveFolder(rel string) string {
	dir := path.Dir(rel)
	if dir == "." || dir == "/" {
		return ""
	}
	parts := strings.Split(dir, "/")
	for len(parts) > 0 {
		switch strings.ToLower(parts[0]) {
		case "notes", "markdown", "md":
			parts = parts[1:]
		default:
			if parts[0] == "" {
				parts = parts[1:]
				continue
			}
			return parts[0]
		}
	}
	return ""
}

func markdownBlocks(body string) []store.Block {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\r", "\n")
	lines := strings.Split(body, "\n")
	blocks := make([]store.Block, 0)
	var paragraph []string
	var quote []string
	var code []string
	inCode := false
	var fenceMarker string
	language := ""

	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		text := joinMarkdownParagraph(paragraph)
		paragraph = nil
		if strings.TrimSpace(text) == "" {
			return
		}
		blocks = append(blocks, store.Block{Type: "text", Text: text})
	}
	flushQuote := func() {
		if len(quote) == 0 {
			return
		}
		text := strings.TrimSpace(strings.Join(quote, "\n"))
		quote = nil
		if text != "" {
			blocks = append(blocks, store.Block{Type: "quote", Text: text})
		}
	}
	flushCode := func() {
		if !inCode {
			return
		}
		text := strings.Join(code, "\n")
		props := map[string]any{}
		if language != "" {
			props["language"] = language
		}
		code = nil
		inCode = false
		language = ""
		blocks = append(blocks, store.Block{Type: "code", Text: text, Props: props})
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if inCode {
			if strings.HasPrefix(trimmed, fenceMarker) {
				fenceMarker = ""
				flushCode()
			} else {
				code = append(code, line)
			}
			continue
		}
		if marker, info, ok := markdownFence(line); ok {
			flushParagraph()
			flushQuote()
			inCode = true
			fenceMarker = marker
			if fields := strings.Fields(info); len(fields) > 0 {
				language = strings.Trim(fields[0], "{}")
			}
			continue
		}
		if trimmed == "" {
			flushParagraph()
			flushQuote()
			continue
		}

		if strings.HasPrefix(trimmed, ">") {
			flushParagraph()
			content := strings.TrimPrefix(trimmed, ">")
			content = strings.TrimPrefix(content, " ")
			quote = append(quote, content)
			continue
		}
		if len(quote) > 0 {
			flushQuote()
		}

		if len(paragraph) == 1 {
			if markdownSetextOne.MatchString(trimmed) {
				heading := strings.TrimSpace(paragraph[0])
				paragraph = nil
				if heading != "" {
					blocks = append(blocks, store.Block{Type: "heading1", Text: heading})
				}
				continue
			}
			if markdownSetextTwo.MatchString(trimmed) {
				heading := strings.TrimSpace(paragraph[0])
				paragraph = nil
				if heading != "" {
					blocks = append(blocks, store.Block{Type: "heading2", Text: heading})
				}
				continue
			}
		}

		if strings.Contains(trimmed, "|") && i+1 < len(lines) && isMarkdownTableSeparator(lines[i+1]) {
			flushParagraph()
			rows := []string{line, lines[i+1]}
			j := i + 2
			for j < len(lines) && strings.TrimSpace(lines[j]) != "" && strings.Contains(lines[j], "|") {
				rows = append(rows, lines[j])
				j++
			}
			blocks = append(blocks, store.Block{Type: "table", Text: strings.Join(rows, "\n")})
			i = j - 1
			continue
		}

		if match := markdownHeadingPattern.FindStringSubmatch(trimmed); match != nil {
			flushParagraph()
			level := len(match[1])
			if level > 3 {
				level = 3
			}
			text := strings.TrimSpace(markdownClosingHashes.ReplaceAllString(match[2], ""))
			if text != "" {
				blocks = append(blocks, store.Block{Type: "heading" + strconv.Itoa(level), Text: text})
			}
			continue
		}

		if markdownDivider.MatchString(trimmed) {
			flushParagraph()
			blocks = append(blocks, store.Block{Type: "divider"})
			continue
		}

		if match := markdownImagePattern.FindStringSubmatch(line); match != nil {
			flushParagraph()
			alt := strings.TrimSpace(match[1])
			src := strings.TrimSpace(match[2])
			props := map[string]any{"src": src}
			if alt != "" {
				props["alt"] = alt
			}
			blocks = append(blocks, store.Block{Type: "image", Text: alt, Props: props})
			continue
		}

		if match := markdownTodoPattern.FindStringSubmatch(line); match != nil {
			flushParagraph()
			blocks = append(blocks, store.Block{
				Type: "todo", Text: strings.TrimSpace(match[2]),
				Checked: strings.EqualFold(match[1], "x"),
			})
			continue
		}
		if match := markdownBulletPattern.FindStringSubmatch(line); match != nil {
			flushParagraph()
			blocks = append(blocks, store.Block{Type: "bullet", Text: strings.TrimSpace(match[1])})
			continue
		}
		if match := markdownNumberPattern.FindStringSubmatch(line); match != nil {
			flushParagraph()
			blocks = append(blocks, store.Block{Type: "numbered", Text: strings.TrimSpace(match[1])})
			continue
		}

		paragraph = append(paragraph, line)
	}

	if inCode {
		flushCode()
	}
	flushQuote()
	flushParagraph()
	if len(blocks) > notesArchiveMaxBlocks {
		blocks = blocks[:notesArchiveMaxBlocks]
	}
	return blocks
}

func markdownFence(line string) (marker, info string, ok bool) {
	trimmed := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(trimmed, "```"):
		return "```", strings.TrimSpace(strings.TrimLeft(trimmed, "`")), true
	case strings.HasPrefix(trimmed, "~~~"):
		return "~~~", strings.TrimSpace(strings.TrimLeft(trimmed, "~")), true
	default:
		return "", "", false
	}
}

func isMarkdownTableSeparator(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.Contains(trimmed, "|") {
		return false
	}
	trimmed = strings.Trim(trimmed, "|")
	cells := strings.Split(trimmed, "|")
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if !markdownTableSep.MatchString(strings.TrimSpace(cell)) {
			return false
		}
	}
	return true
}

func joinMarkdownParagraph(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		text := strings.TrimSpace(line)
		if i > 0 {
			previous := lines[i-1]
			if strings.HasSuffix(previous, "  ") || strings.HasSuffix(previous, "\\") {
				b.WriteString("\n")
			} else {
				b.WriteString(" ")
			}
		}
		b.WriteString(text)
	}
	return strings.TrimSpace(b.String())
}

func rewriteMarkdownLinks(body string, rewrite func(string) string) string {
	return markdownLinkPattern.ReplaceAllStringFunc(body, func(match string) string {
		parts := markdownLinkPattern.FindStringSubmatch(match)
		if len(parts) < 4 {
			return match
		}
		target := parts[2]
		replacement := rewrite(target)
		if replacement == target {
			return match
		}
		return parts[1] + replacement + parts[3]
	})
}

func relativeMediaTarget(target string) bool {
	value := strings.TrimSpace(strings.Trim(target, "<>"))
	if value == "" {
		return false
	}
	lower := strings.ToLower(value)
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:", "data:", "#", "/", "//"} {
		if strings.HasPrefix(lower, prefix) {
			return false
		}
	}
	return true
}

func cleanLinkTarget(target string) string {
	value := strings.TrimSpace(strings.Trim(target, "<>"))
	if index := strings.IndexAny(value, "?#"); index >= 0 {
		value = value[:index]
	}
	if decoded, err := url.PathUnescape(value); err == nil {
		return decoded
	}
	return value
}
