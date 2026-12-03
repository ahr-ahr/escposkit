package escpos

// Separator appends a separator line using the specified character and length.
func (d *Document) Separator(char byte, length int) *Document {
	if length <= 0 {
		return d
	}

	line := make([]byte, length)

	for i := range line {
		line[i] = char
	}

	d.addCommand(line)

	return d
}

// KeyValue appends a left-aligned key and right-aligned value.
func (d *Document) KeyValue(key, value string, width int) *Document {
	if width <= 0 {
		return d
	}

	line := key + value

	if len(line) < width {
		padding := width - len(line)
		line = key + string(makeSpaces(padding)) + value
	}

	d.addCommand([]byte(line))

	return d
}

func makeSpaces(count int) []byte {
	spaces := make([]byte, count)

	for i := range spaces {
		spaces[i] = ' '
	}

	return spaces
}

// Columns appends text in equally sized columns.
func (d *Document) Columns(width int, values ...string) *Document {
	if width <= 0 || len(values) == 0 {
		return d
	}

	columnWidth := width / len(values)

	var line []byte

	for i, value := range values {
		if i == len(values)-1 {
			line = append(line, []byte(value)...)
			break
		}

		column := []byte(value)

		if len(column) > columnWidth {
			column = column[:columnWidth]
		}

		line = append(line, column...)

		padding := columnWidth - len(column)

		for j := 0; j < padding; j++ {
			line = append(line, ' ')
		}
	}

	d.addCommand(line)

	return d
}
