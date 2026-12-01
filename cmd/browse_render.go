package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/metruzanca/advent/internal/ui"
)

// cell is one table entry. Styling is applied after padding so color escapes
// never disturb the column widths.
type cell struct {
	text  string
	style ui.Style
}

func plain(text string) cell { return cell{text: text} }

func styled(text string, style ui.Style) cell { return cell{text: text, style: style} }

// table renders a left-aligned, padded table. The last column is never padded
// so trailing whitespace does not end up in logs and diffs.
type table struct {
	headers []string
	// maxWidths caps the rendered width of each column. Zero means no cap.
	maxWidths []int
	rows      [][]cell
}

func (t *table) add(cells ...cell) {
	t.rows = append(t.rows, cells)
}

func (t *table) render(u *ui.UI, w io.Writer) {
	widths := t.layout(ui.Width(w))
	header := make([]cell, len(t.headers))
	for i, name := range t.headers {
		header[i] = styled(name, ui.Header)
	}
	fmt.Fprintln(w, renderRow(u, header, widths))
	for _, row := range t.rows {
		fmt.Fprintln(w, renderRow(u, row, widths))
	}
}

// layout sizes the columns, honoring the per-column caps and shrinking the
// widest columns until the table fits the terminal. Widths are never reduced
// below minColumnWidth, so a tiny terminal still shows truncated text rather
// than columns collapsing to nothing.
func (t *table) layout(available int) []int {
	widths := make([]int, len(t.headers))
	for i, header := range t.headers {
		widths[i] = runeLen(header)
	}
	for _, row := range t.rows {
		for i, c := range row {
			if i >= len(widths) || runeLen(c.text) <= widths[i] {
				continue
			}
			widths[i] = runeLen(c.text)
		}
	}
	for i := range widths {
		if i < len(t.maxWidths) && t.maxWidths[i] > 0 && widths[i] > t.maxWidths[i] {
			widths[i] = t.maxWidths[i]
		}
	}
	if available <= 0 {
		return widths
	}
	const gutter = 2
	total := func() int {
		sum := gutter * (len(widths) - 1)
		for _, width := range widths {
			sum += width
		}
		return sum
	}
	for total() > available {
		widest := -1
		for i := len(widths) - 1; i >= 0; i-- {
			if widths[i] <= minColumnWidth {
				continue
			}
			if widest == -1 || widths[i] > widths[widest] {
				widest = i
			}
		}
		if widest == -1 {
			break
		}
		widths[widest]--
	}
	return widths
}

const minColumnWidth = 8

func renderRow(u *ui.UI, row []cell, widths []int) string {
	var b strings.Builder
	for i := 0; i < len(widths); i++ {
		var c cell
		if i < len(row) {
			c = row[i]
		}
		text := c.text
		if i < len(widths)-1 {
			text = padCell(text, widths[i]) + "  "
		} else {
			text = truncateCell(text, widths[i])
		}
		b.WriteString(u.StyleOut(c.style, text))
	}
	return b.String()
}

func padCell(text string, width int) string {
	text = truncateCell(text, width)
	if padding := width - runeLen(text); padding > 0 {
		return text + strings.Repeat(" ", padding)
	}
	return text
}

func truncateCell(text string, width int) string {
	runes := []rune(text)
	if len(runes) <= width || width <= 0 {
		return text
	}
	if width == 1 {
		return string(runes[:1])
	}
	return string(runes[:width-1]) + "…"
}

func runeLen(s string) int { return len([]rune(s)) }

// wrap breaks text on spaces so no line exceeds width.
func wrap(text string, width int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	current := words[0]
	for _, word := range words[1:] {
		if len(current)+1+len(word) <= width {
			current += " " + word
			continue
		}
		lines = append(lines, current)
		current = word
	}
	return append(lines, current)
}
