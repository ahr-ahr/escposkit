package escpos

import (
	"strings"
	"unicode/utf8"
)

// CharacterSpacing sets the horizontal space between characters.
// The value is measured in dots.
func (d *Document) CharacterSpacing(spacing byte) *Document {
	d.addCommand([]byte{
		0x1B,
		0x20,
		spacing,
	})

	return d
}

// LineSpacing sets the distance between lines in dots.
func (d *Document) LineSpacing(spacing byte) *Document {
	d.addCommand([]byte{
		0x1B,
		0x33,
		spacing,
	})

	return d
}

// DefaultLineSpacing restores the printer's default line spacing.
func (d *Document) DefaultLineSpacing() *Document {
	d.addCommand([]byte{
		0x1B,
		0x32,
	})

	return d
}

// WrapText appends text wrapped to the specified width.
func (d *Document) WrapText(value string, width int) *Document {
	if width <= 0 || value == "" {
		return d
	}

	words := strings.Fields(value)

	var lines []string
	var currentLine string
	currentLen := 0

	for _, word := range words {
		wordLen := utf8.RuneCountInString(word)

		if currentLine == "" {
			currentLine = word
			currentLen = wordLen
			continue
		}

		if currentLen+1+wordLen <= width {
			currentLine += " " + word
			currentLen += 1 + wordLen
		} else {
			lines = append(lines, currentLine)
			currentLine = word
			currentLen = wordLen
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	d.addCommand(d.encodeText(strings.Join(lines, "\n")))

	return d
}

// WrapTextAuto appends text wrapped to the document's configured CharacterWidth.
func (d *Document) WrapTextAuto(value string) *Document {
	return d.WrapText(value, d.config.CharacterWidth)
}
