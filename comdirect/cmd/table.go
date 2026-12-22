package cmd

import (
	"io"
	"strings"
	"unicode/utf8"
)

type alignment int

const (
	alignLeft alignment = iota
	alignRight
)

// table renders rows as plain columns or in a markdown-like format:
//
//	|  ID  | BALANCE |
//	|------|---------|
//	| A1   |   10,00 |
//	caption
//
// Markdown headers are centered, cells are left aligned unless a column alignment is
// given. Cells are never wrapped.
type table struct {
	header  []string
	align   []alignment
	rows    [][]string
	caption string
}

// newTable creates a table with the given header. Optional alignments apply
// to the columns in order; columns without one are left aligned.
func newTable(header []string, align ...alignment) *table {
	return &table{header: header, align: align}
}

func (t *table) Append(row []string) {
	t.rows = append(t.rows, row)
}

// SetCaption sets a line of text printed below the table.
func (t *table) SetCaption(caption string) {
	t.caption = caption
}

func (t *table) columnWidths() []int {
	widths := make([]int, len(t.header))
	for i, h := range t.header {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range t.rows {
		for i := 0; i < len(row) && i < len(widths); i++ {
			widths[i] = max(widths[i], utf8.RuneCountInString(row[i]))
		}
	}
	return widths
}

// renderPlain writes the table as columns separated by spaces, without the caption.
func (t *table) renderPlain(w io.Writer) error {
	widths := t.columnWidths()
	var b strings.Builder
	for _, row := range append([][]string{t.header}, t.rows...) {
		cells := make([]string, len(widths))
		for i, width := range widths {
			var cell string
			if i < len(row) {
				cell = row[i]
			}
			cells[i] = pad(cell, width, t.columnAlignment(i))
		}
		b.WriteString(strings.TrimRight(strings.Join(cells, "  "), " ") + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func (t *table) renderMarkdown(w io.Writer) error {
	widths := t.columnWidths()
	var b strings.Builder
	writeLine := func(cell func(i int) string) {
		b.WriteString("|")
		for i := range widths {
			b.WriteString(" " + cell(i) + " |")
		}
		b.WriteString("\n")
	}

	writeLine(func(i int) string { return pad(t.header[i], widths[i], center) })
	b.WriteString("|")
	for _, width := range widths {
		b.WriteString(strings.Repeat("-", width+2) + "|")
	}
	b.WriteString("\n")
	for _, row := range t.rows {
		writeLine(func(i int) string {
			var cell string
			if i < len(row) {
				cell = row[i]
			}
			return pad(cell, widths[i], t.columnAlignment(i))
		})
	}
	if t.caption != "" {
		b.WriteString(t.caption + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func (t *table) columnAlignment(i int) alignment {
	if i < len(t.align) {
		return t.align[i]
	}
	return alignLeft
}

// center is only used for headers and is not exposed as a column alignment.
const center alignment = -1

func pad(s string, width int, align alignment) string {
	space := width - utf8.RuneCountInString(s)
	switch align {
	case alignRight:
		return strings.Repeat(" ", space) + s
	case center:
		left := space / 2
		return strings.Repeat(" ", left) + s + strings.Repeat(" ", space-left)
	default:
		return s + strings.Repeat(" ", space)
	}
}

// truncate shortens s to at most n characters without splitting multi-byte characters.
func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
