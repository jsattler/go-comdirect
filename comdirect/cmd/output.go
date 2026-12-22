package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

const (
	formatTable    = "table"
	formatWide     = "wide"
	formatJSON     = "json"
	formatCSV      = "csv"
	formatMarkdown = "markdown"
)

var formats = []string{formatTable, formatWide, formatJSON, formatCSV, formatMarkdown}

// column describes how a field of T is printed.
type column[T any] struct {
	// key selects the column with --columns.
	key    string
	header string
	align  alignment
	// wide columns are only printed with "-o wide" or when selected with --columns.
	wide  bool
	value func(T) string
	// short optionally replaces value in the table and markdown formats.
	short func(T) string
}

// result is the data printed by a command.
type result[T any] struct {
	// raw is printed as JSON.
	raw  any
	rows []T
	// footer maps column keys to the cells of an additional last row, which is left out of CSV.
	footer map[string]string
	// caption is left out of CSV.
	caption string
}

type printer[T any] struct {
	format  string
	columns []column[T]
	out     io.Writer
	errOut  io.Writer
}

// newPrinter validates the output flags. Call it before sending requests, so that invalid
// flags are reported first.
func newPrinter[T any](cmd *cobra.Command, columns []column[T]) (*printer[T], error) {
	p := &printer[T]{format: outputFlag, out: cmd.OutOrStdout(), errOut: cmd.ErrOrStderr()}
	if !slices.Contains(formats, p.format) {
		return nil, usageErrorf("unknown output format %q, must be one of: %s", p.format, strings.Join(formats, ", "))
	}

	if !cmd.Flags().Changed("columns") {
		for _, c := range columns {
			if !c.wide || p.format == formatWide {
				p.columns = append(p.columns, c)
			}
		}
		return p, nil
	}

	if p.format == formatJSON {
		return nil, usageErrorf("--columns can't be used with the %s format", formatJSON)
	}
	keys := make([]string, len(columns))
	for i, c := range columns {
		keys[i] = c.key
	}
	for _, key := range columnsFlag {
		i := slices.Index(keys, strings.TrimSpace(key))
		if i < 0 {
			return nil, usageErrorf("unknown column %q, must be one of: %s", key, strings.Join(keys, ", "))
		}
		p.columns = append(p.columns, columns[i])
	}
	if len(p.columns) == 0 {
		return nil, usageErrorf("--columns needs at least one of: %s", strings.Join(keys, ", "))
	}
	return p, nil
}

func (p *printer[T]) print(r result[T]) error {
	switch p.format {
	case formatJSON:
		return p.printJSON(r)
	case formatCSV:
		return p.printCSV(r)
	default:
		return p.printTable(r)
	}
}

func (p *printer[T]) printJSON(r result[T]) error {
	b, err := json.MarshalIndent(r.raw, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(p.out, string(b))
	return err
}

func (p *printer[T]) printCSV(r result[T]) error {
	w := csv.NewWriter(p.out)
	records := [][]string{p.header()}
	for _, row := range r.rows {
		record := make([]string, len(p.columns))
		for i, c := range p.columns {
			record[i] = c.value(row)
		}
		records = append(records, record)
	}
	return w.WriteAll(records)
}

func (p *printer[T]) printTable(r result[T]) error {
	align := make([]alignment, len(p.columns))
	for i, c := range p.columns {
		align[i] = c.align
	}
	t := newTable(p.header(), align...)
	for _, row := range r.rows {
		cells := make([]string, len(p.columns))
		for i, c := range p.columns {
			value := c.value
			if c.short != nil && p.format != formatWide {
				value = c.short
			}
			cells[i] = p.cell(value(row))
		}
		t.Append(cells)
	}
	if r.footer != nil {
		cells := make([]string, len(p.columns))
		for i, c := range p.columns {
			cells[i] = r.footer[c.key]
		}
		t.Append(cells)
	}

	if p.format == formatMarkdown {
		t.SetCaption(r.caption)
		return t.renderMarkdown(p.out)
	}
	if err := t.renderPlain(p.out); err != nil {
		return err
	}
	if r.caption != "" {
		fmt.Fprintln(p.errOut, r.caption)
	}
	return nil
}

// cell keeps a value on a single line and within its table column.
func (p *printer[T]) cell(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(s)
	if p.format == formatMarkdown {
		s = strings.ReplaceAll(s, "|", `\|`)
	}
	return s
}

func (p *printer[T]) header() []string {
	header := make([]string, len(p.columns))
	for i, c := range p.columns {
		header[i] = c.header
	}
	return header
}
