package escpos

import "strings"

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
