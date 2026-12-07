package escpos

import "strings"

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

	for _, word := range words {
		if currentLine == "" {
			currentLine = word
			continue
		}

		if len(currentLine)+1+len(word) <= width {
			currentLine += " " + word
		} else {
			lines = append(lines, currentLine)
			currentLine = word
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	d.addCommand([]byte(strings.Join(lines, "\n")))

	return d
}