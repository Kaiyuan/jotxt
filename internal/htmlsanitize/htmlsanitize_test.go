package htmlsanitize

import (
	"strings"
	"testing"
)

func TestFragmentRemovesExecutableMarkup(t *testing.T) {
	input := `<div onclick="alert(1)">
		<script>alert(2)</script>
		<style>body{display:none}</style>
		<p style="color:#333;position:fixed;background-image:url(https://evil.test/x.png)">Hello <b>world</b></p>
		<a href="javascript:alert(3)">bad</a>
		<img src="x.png" onerror="alert(4)">
		<iframe src="https://evil.test"></iframe>
		<svg onload="alert(5)"><text>svg</text></svg>
	</div>`
	out := Fragment(input, Options{BaseURL: "https://example.com/read/article"})
	for _, bad := range []string{"script", "onclick", "onerror", "javascript:", "position", "background-image", "iframe", "svg", "<style"} {
		if strings.Contains(strings.ToLower(out), bad) {
			t.Fatalf("sanitized output leaked %q: %s", bad, out)
		}
	}
	for _, want := range []string{"Hello", "<b>world</b>", "color: #333", `src="https://example.com/read/x.png"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in %s", want, out)
		}
	}
}

func TestFragmentKeepsStyledArticleMarkup(t *testing.T) {
	input := `<article><h2 style="font-size:28px;font-family:Georgia, serif;color:rgb(30, 30, 30)">Title</h2>
	<p style="margin-top:12px;padding-left:4px;line-height:1.6">Text <em>emphasis</em></p>
	<ul><li style="list-style-type:square">One</li></ul>
	<table><tr><td colspan="2" style="border-top: 1px solid #ccc">Cell</td></tr></table>
	<img src="data:image/png;base64,iVBORw0KGgo=" alt="dot"></article>`
	out := Fragment(input, Options{BaseURL: "https://example.com/"})
	for _, want := range []string{
		"<article>", "<h2", "font-size: 28px", "font-family: Georgia, serif",
		"<p", "margin-top: 12px", "padding-left: 4px", "<em>emphasis</em>",
		`<li style="list-style-type: square">`, `colspan="2"`, "border-top: 1px solid #ccc",
		`src="data:image/png;base64,iVBORw0KGgo="`, `loading="lazy"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in %s", want, out)
		}
	}
}

func TestFragmentErrorsOnOversize(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 400; i++ {
		b.WriteString("<p>")
		b.WriteString(strings.Repeat("a", 1000))
		b.WriteString("</p>")
	}
	out := Fragment(b.String(), Options{MaxLen: 4096})
	if len(out) > 4096 {
		t.Fatalf("output was %d bytes, want at most 4096", len(out))
	}
	if out == "" {
		t.Fatal("expected a truncated fragment")
	}
}

func TestSafeColor(t *testing.T) {
	for _, ok := range []string{"#fff", "#ffffff", "#ffffffff", "rgb(1, 2, 3)", "rgba(1, 2, 3, 0.5)", "hsl(10, 20%, 30%)", "blue"} {
		if SafeColor(ok) == "" {
			t.Fatalf("expected %q to be accepted", ok)
		}
	}
	for _, bad := range []string{"", "red; background-image:url(//evil)", "url(https://evil.test)", "#12", "expression(alert(1))", "rgb(1,2,3) url(x)"} {
		if SafeColor(bad) != "" {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}
