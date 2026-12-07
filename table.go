package escpos

import (
	"strings"
)

// Column defines the character width and text alignment for a table column.
type Column struct {
	Width int
	Align Alignment
}

// Table builds aligned, multi-column text rows with automatic word-wrapping.
type Table struct {
	doc        *Document
	cols       []Column
	totalWidth int
}

// NewTable creates a new Table attached to the Document.
// Columns with Width <= 0 are ignored.
func (d *Document) NewTable(cols ...Column) *Table {
	validCols := make([]Column, 0, len(cols))
	totalWidth := 0
	for _, c := range cols {
		if c.Width > 0 {
			validCols = append(validCols, c)
			totalWidth += c.Width
		}
	}
	return &Table{
		doc:        d,
		cols:       validCols,
		totalWidth: totalWidth,
	}
}

// Row adds a row of text cells to the table.
// Long text automatically wraps onto multiple lines within its column width.
func (t *Table) Row(cells ...string) *Table {
	if t.doc == nil || len(t.cols) == 0 {
		return t
	}

	wrapped := make([][]string, len(t.cols))
	maxLines := 1

	for i, col := range t.cols {
		text := ""
		if i < len(cells) {
			text = cells[i]
		}
		lines := wrapText(text, col.Width)
		wrapped[i] = lines
		if len(lines) > maxLines {
			maxLines = len(lines)
		}
	}

	var sb strings.Builder
	sb.Grow((t.totalWidth + 1) * maxLines)

	for lineIdx := 0; lineIdx < maxLines; lineIdx++ {
		for colIdx, col := range t.cols {
			cellLine := ""
			if lineIdx < len(wrapped[colIdx]) {
				cellLine = wrapped[colIdx][lineIdx]
			}
			writeAligned(&sb, cellLine, col.Width, col.Align)
		}
		sb.WriteByte('\n')
	}

	t.doc.addCommand(t.doc.encodeText(sb.String()))
	return t
}

// Separator prints a horizontal line matching the total table width (e.g. '-').
func (t *Table) Separator(char rune) *Table {
	if t.doc == nil || t.totalWidth <= 0 {
		return t
	}
	if char == 0 {
		char = '-'
	}
	var sb strings.Builder
	sb.Grow(t.totalWidth + 1)
	for i := 0; i < t.totalWidth; i++ {
		sb.WriteRune(char)
	}
	sb.WriteByte('\n')
	t.doc.addCommand(t.doc.encodeText(sb.String()))
	return t
}

// Done returns the parent Document for fluent method chaining.
func (t *Table) Done() *Document {
	return t.doc
}

// wrapText splits text into lines of at most width runes, preserving words when possible.
func wrapText(text string, width int) []string {
	if width <= 0 {
		return nil
	}
	if text == "" {
		return []string{""}
	}

	var lines []string
	// Respect explicit newlines first
	paragraphs := strings.Split(text, "\n")

	for _, para := range paragraphs {
		words := strings.Fields(para)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}

		current := ""
		currentLen := 0

		for _, word := range words {
			wordRunes := []rune(word)
			wordLen := len(wordRunes)

			// If a single word is longer than the column width, hard-break it
			if wordLen > width {
				if currentLen > 0 {
					lines = append(lines, current)
					current = ""
					currentLen = 0
				}
				for len(wordRunes) > width {
					lines = append(lines, string(wordRunes[:width]))
					wordRunes = wordRunes[width:]
				}
				current = string(wordRunes)
				currentLen = len(wordRunes)
				continue
			}

			if currentLen == 0 {
				current = word
				currentLen = wordLen
			} else if currentLen+1+wordLen <= width {
				current += " " + word
				currentLen += 1 + wordLen
			} else {
				lines = append(lines, current)
				current = word
				currentLen = wordLen
			}
		}

		if currentLen > 0 {
			lines = append(lines, current)
		}
	}

	return lines
}

func writeAligned(sb *strings.Builder, text string, width int, align Alignment) {
	runes := []rune(text)
	n := len(runes)
	if n > width {
		runes = runes[:width]
		n = width
	}

	pad := width - n
	switch align {
	case AlignRight:
		writeSpaces(sb, pad)
		sb.WriteString(string(runes))
	case AlignCenter:
		leftPad := pad / 2
		rightPad := pad - leftPad
		writeSpaces(sb, leftPad)
		sb.WriteString(string(runes))
		writeSpaces(sb, rightPad)
	default: // AlignLeft
		sb.WriteString(string(runes))
		writeSpaces(sb, pad)
	}
}

func writeSpaces(sb *strings.Builder, count int) {
	for i := 0; i < count; i++ {
		sb.WriteByte(' ')
	}
}