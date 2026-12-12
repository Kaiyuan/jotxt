package markdown

import (
	"strings"
	"testing"
)

func TestRenderInlineFormatting(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"plain text", "plain text"},
		{"**bold**", "<strong>bold</strong>"},
		{"__bold__", "<strong>bold</strong>"},
		{"*italic*", "<em>italic</em>"},
		{"_italic_", "<em>italic</em>"},
		{"***both***", "<strong><em>both</em></strong>"},
		{"~~gone~~", "<del>gone</del>"},
		{"`code`", "<code>code</code>"},
		{"`` a ` b ``", "<code>a ` b</code>"},
		{"[JOTXT](https://example.com/a?b=1&c=2)", `<a href="https://example.com/a?b=1&amp;c=2" target="_blank" rel="noopener noreferrer nofollow">JOTXT</a>`},
		{"<https://example.com>", `<a href="https://example.com" target="_blank" rel="noopener noreferrer nofollow">https://example.com</a>`},
		{"![alt](/media/u/a.png)", `<img src="/media/u/a.png" alt="alt" loading="lazy" decoding="async">`},
		{"line one\nline two", "line one<br>line two"},
		{`\*literal\*`, "*literal*"},
		{"snake_case and 2 * 3 * 4", "snake_case and 2 * 3 * 4"},
	}
	for _, tc := range cases {
		got := RenderInline(tc.input)
		if got != tc.want {
			t.Errorf("RenderInline(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestRenderInlineEscapesRawHTML(t *testing.T) {
	out := RenderInline(`<script>alert("x")</script> **ok**`)
	if strings.Contains(out, "<script") || strings.Contains(out, "alert(\"x\")") {
		t.Fatalf("raw HTML leaked: %s", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Fatalf("script tag was not escaped: %s", out)
	}
}

func TestRenderInlineRejectsUnsafeLinks(t *testing.T) {
	out := RenderInline(`[x](javascript:alert(1)) [y](data:text/html,<b>)`)
	if strings.Contains(out, "<a ") {
		t.Fatalf("unsafe link rendered as an anchor: %s", out)
	}
	if !strings.Contains(out, "[x]") || !strings.Contains(out, "[y]") {
		t.Fatalf("unsafe links should remain literal text: %s", out)
	}
}

func TestSafeLink(t *testing.T) {
	allowed := []string{"https://example.com", "http://example.com", "mailto:a@example.com", "/media/u/a.png", "#anchor", "../other"}
	for _, value := range allowed {
		if SafeLink(value) == "" {
			t.Errorf("SafeLink(%q) should be allowed", value)
		}
	}
	blocked := []string{"javascript:alert(1)", "data:text/html,x", "vbscript:x", ""}
	for _, value := range blocked {
		if SafeLink(value) != "" {
			t.Errorf("SafeLink(%q) should be rejected", value)
		}
	}
}
