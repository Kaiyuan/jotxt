package markdown

import (
	"regexp"
	"strings"
)

var tableAlignPattern = regexp.MustCompile(`^:?-{3,}:?$`)

// RenderTable converts a GitHub-flavored Markdown table to safe HTML. It
// returns an empty string when the source is not a valid table.
func RenderTable(source string) string {
	lines := make([]string, 0, 8)
	for _, line := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) < 2 {
		return ""
	}
	if !strings.Contains(lines[0], "|") || !strings.Contains(lines[1], "|") {
		return ""
	}
	headers := splitTableRow(lines[0])
	separator := splitTableRow(lines[1])
	if len(headers) == 0 || len(separator) != len(headers) {
		return ""
	}
	alignments := make([]string, len(separator))
	for i, cell := range separator {
		value := strings.ReplaceAll(cell, " ", "")
		if !tableAlignPattern.MatchString(value) {
			return ""
		}
		switch {
		case strings.HasPrefix(value, ":") && strings.HasSuffix(value, ":"):
			alignments[i] = "center"
		case strings.HasSuffix(value, ":"):
			alignments[i] = "right"
		case strings.HasPrefix(value, ":"):
			alignments[i] = "left"
		}
	}

	var out strings.Builder
	out.WriteString(`<div class="pub-table-wrap"><table class="pub-table"><thead><tr>`)
	for i, header := range headers {
		out.WriteString(tableCell("th", header, alignments[i]))
	}
	out.WriteString(`</tr></thead>`)
	if len(lines) > 2 {
		out.WriteString(`<tbody>`)
		for _, line := range lines[2:] {
			if !strings.Contains(line, "|") {
				continue
			}
			out.WriteString(`<tr>`)
			cells := splitTableRow(line)
			for i := 0; i < len(headers); i++ {
				value := ""
				if i < len(cells) {
					value = cells[i]
				}
				out.WriteString(tableCell("td", value, alignments[i]))
			}
			out.WriteString(`</tr>`)
		}
		out.WriteString(`</tbody>`)
	}
	out.WriteString(`</table></div>`)
	return out.String()
}

func splitTableRow(line string) []string {
	value := strings.TrimSpace(line)
	if strings.HasPrefix(value, "|") {
		value = value[1:]
	}
	if strings.HasSuffix(value, "|") && !strings.HasSuffix(value, `\|`) {
		value = value[:len(value)-1]
	}
	cells := make([]string, 0, 8)
	var cell strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) && value[i+1] == '|' {
			cell.WriteByte('|')
			i++
			continue
		}
		if value[i] == '|' {
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
			continue
		}
		cell.WriteByte(value[i])
	}
	cells = append(cells, strings.TrimSpace(cell.String()))
	return cells
}

func tableCell(tag, value, align string) string {
	style := ""
	if align != "" {
		style = ` style="text-align:` + align + `"`
	}
	return "<" + tag + style + ">" + RenderInline(value) + "</" + tag + ">"
}
