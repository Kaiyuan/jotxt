package store

import (
	"net/url"
	"strings"
)

// sanitizeMediaBlocks validates image and video blocks. A broken media block is
// degraded to a text block instead of leaving the editor with an empty frame.
func sanitizeMediaBlocks(blocks []Block) {
	for i := range blocks {
		block := &blocks[i]
		if block.Type != "image" && block.Type != "video" {
			continue
		}
		if block.Props == nil {
			block.Props = map[string]any{}
		}
		src := safeMediaURL(propValue(block.Props, "src"))
		if src == "" {
			text := strings.TrimSpace(block.Text)
			if text == "" {
				text = strings.TrimSpace(propValue(block.Props, "alt"))
			}
			block.Type = "text"
			block.Text = text
			block.Props = map[string]any{}
			continue
		}
		block.Props["src"] = src
		if alt := strings.TrimSpace(propValue(block.Props, "alt")); alt == "" {
			delete(block.Props, "alt")
		} else {
			block.Props["alt"] = truncateRunes(alt, 300)
		}
		if block.Type == "video" {
			poster := safeMediaURL(propValue(block.Props, "poster"))
			if poster == "" {
				delete(block.Props, "poster")
			} else {
				block.Props["poster"] = poster
			}
		}
		for _, key := range []string{"width", "height"} {
			if value, ok := block.Props[key]; ok {
				if number := clampDimension(value); number > 0 {
					block.Props[key] = number
				} else {
					delete(block.Props, key)
				}
			}
		}
		block.Text = truncateRunes(block.Text, 500)
	}
}

// safeMediaURL accepts media stored by this server or a plain http(s) URL. The
// extension replaces remote files with /media/ URLs when it can download them,
// but a hotlink is a better fallback than dropping the media entirely.
func safeMediaURL(value string) string {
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

func propValue(props map[string]any, key string) string {
	value, _ := props[key].(string)
	return value
}

func clampDimension(value any) int {
	var number float64
	switch v := value.(type) {
	case float64:
		number = v
	case int:
		number = float64(v)
	case int64:
		number = float64(v)
	default:
		return 0
	}
	if number < 1 || number > 20000 {
		return 0
	}
	return int(number)
}
