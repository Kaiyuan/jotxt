package markdown

import (
	"strings"
	"testing"
)

func TestRenderTable(t *testing.T) {
	source := "| Name | **Value** |\n| :--- | ---: |\n| one | `code` |\n| two | [link](https://example.com) |"
	out := RenderTable(source)
	for _, want := range []string{
		`<table class="pub-table">`,
		`<th style="text-align:left">Name</th>`,
		`<th style="text-align:right"><strong>Value</strong></th>`,
		`<td style="text-align:left">one</td>`,
		`<td style="text-align:right"><code>code</code></td>`,
		`<a href="https://example.com"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderTable missing %q:\n%s", want, out)
		}
	}
}

func TestRenderTableRejectsInvalidSource(t *testing.T) {
	cases := []string{
		"",
		"not a table",
		"| a | b |\n| nope |\n| 1 | 2 |",
		"| a | b |\n| --- | --- |\n| <script> | x |",
	}
	for _, input := range cases {
		out := RenderTable(input)
		if input == "| a | b |\n| --- | --- |\n| <script> | x |" {
			if strings.Contains(out, "<script>") {
				t.Fatalf("table cell HTML leaked: %s", out)
			}
			continue
		}
		if out != "" {
			t.Fatalf("RenderTable(%q) should be invalid, got %s", input, out)
		}
	}
}

func TestRenderTableEscapedPipe(t *testing.T) {
	source := "| A | B |\n| --- | --- |\n| a \\| b | c |"
	out := RenderTable(source)
	if !strings.Contains(out, `<td>a | b</td>`) {
		t.Fatalf("escaped pipe cell missing:\n%s", out)
	}
	if strings.Contains(out, `a \| b`) {
		t.Fatalf("escaped pipe was not unescaped:\n%s", out)
	}
}
