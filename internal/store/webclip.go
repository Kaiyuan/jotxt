package store

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"jotxt/internal/htmlsanitize"
)

// sanitizeWebClips makes stored web clips safe before they reach the editor or a
// public page. The extension sanitizes as well, but API clients can save blocks
// directly, so storage is the last trusted boundary.
func sanitizeWebClips(blocks []Block) {
	for i := range blocks {
		block := &blocks[i]
		if block.Type != "webclip" {
			continue
		}
		if block.Props == nil {
			block.Props = map[string]any{}
		}
		raw, _ := block.Props["html"].(string)
		source, _ := block.Props["sourceUrl"].(string)
		source = strings.TrimSpace(source)
		if source != "" {
			if parsed, err := url.Parse(source); err != nil || parsed.Host == "" ||
				(parsed.Scheme != "http" && parsed.Scheme != "https") {
				source = ""
			}
		}
		if source == "" {
			delete(block.Props, "sourceUrl")
		} else {
			block.Props["sourceUrl"] = source
		}
		safe := htmlsanitize.Fragment(raw, htmlsanitize.Options{BaseURL: source})
		if safe == "" {
			delete(block.Props, "html")
		} else {
			block.Props["html"] = safe
		}
		for _, key := range []string{"background", "color"} {
			value, _ := block.Props[key].(string)
			if color := htmlsanitize.SafeColor(value); color != "" {
				block.Props[key] = color
			} else {
				delete(block.Props, key)
			}
		}
		for _, key := range []string{"sourceTitle", "mode"} {
			value, _ := block.Props[key].(string)
			value = strings.TrimSpace(value)
			if value == "" {
				delete(block.Props, key)
				continue
			}
			if key == "sourceTitle" && utf8.RuneCountInString(value) > 300 {
				value = truncateRunes(value, 300)
			}
			if key == "mode" && value != "selection" && value != "page" {
				value = "page"
			}
			block.Props[key] = value
		}
	}
}

func truncateRunes(value string, max int) string {
	if max <= 0 || utf8.RuneCountInString(value) <= max {
		return value
	}
	out := make([]rune, 0, max)
	for _, r := range value {
		if len(out) >= max {
			break
		}
		out = append(out, r)
	}
	return string(out)
}
