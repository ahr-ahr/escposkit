package escpos

import "unicode/utf8"

// Alignment represents text alignment modes.
type Alignment byte

const (
	AlignLeft Alignment = iota
	AlignCenter
	AlignRight
)

// FontType represents the built-in printer character font.
type FontType byte

const (
	// FontA selects the standard font (typically 12x24 dots).
	FontA FontType = 0
	// FontB selects the compressed font (typically 9x17 dots).
	FontB FontType = 1
)

// Align sets the text alignment.
func (d *Document) Align(alignment Alignment) *Document {
	if alignment > AlignRight {
		return d
	}

	d.addCommand([]byte{
		0x1B,
		0x61,
		byte(alignment),
	})

	return d
}

// Bold enables or disables bold text.
func (d *Document) Bold(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1B,
		0x45,
		value,
	})

	return d
}

// Underline enables or disables text underlining.
func (d *Document) Underline(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1B,
		0x2D,
		value,
	})

	return d
}

// Invert enables or disables reverse printing mode.
func (d *Document) Invert(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1D,
		0x42,
		value,
	})

	return d
}

// FontSize sets the character width and height multiplier.
// Valid values are 1 through 8.
func (d *Document) FontSize(width, height byte) *Document {
	if width < 1 || width > 8 || height < 1 || height > 8 {
		return d
	}

	value := ((width - 1) << 4) | (height - 1)

	d.addCommand([]byte{
		0x1D,
		0x21,
		value,
	})

	return d
}

// NormalSize restores the normal character size.
func (d *Document) NormalSize() *Document {
	return d.FontSize(1, 1)
}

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

// Divider appends a separator line spanning the document's configured CharacterWidth.
func (d *Document) Divider(char byte) *Document {
	return d.Separator(char, d.config.CharacterWidth)
}


// KeyValue appends a left-aligned key and right-aligned value.
func (d *Document) KeyValue(key, value string, width int) *Document {
	if width <= 0 {
		return d
	}

	line := key + value
	runeLen := utf8.RuneCountInString(key) + utf8.RuneCountInString(value)

	if runeLen < width {
		padding := width - runeLen
		line = key + string(makeSpaces(padding)) + value
	}

	d.addCommand(d.encodeText(line))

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

	var line string

	for i, value := range values {
		if i == len(values)-1 {
			line += value
			break
		}

		runes := []rune(value)

		if len(runes) > columnWidth {
			runes = runes[:columnWidth]
		}

		line += string(runes)

		if padding := columnWidth - len(runes); padding > 0 {
			line += string(makeSpaces(padding))
		}
	}

	d.addCommand(d.encodeText(line))

	return d
}


// Font selects the character font using ESC M n.
func (d *Document) Font(font FontType) *Document {
	if font > FontB {
		return d
	}

	d.addCommand([]byte{
		0x1B,
		0x4D,
		byte(font),
	})

	return d
}

// DoubleStrike enables or disables double-strike printing mode using ESC G n.
func (d *Document) DoubleStrike(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1B,
		0x47,
		value,
	})

	return d
}

// Rotate90 enables or disables 90-degree clockwise rotation mode using ESC V n.
func (d *Document) Rotate90(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1B,
		0x56,
		value,
	})

	return d
}

// UpsideDown enables or disables upside-down printing mode using ESC { n.
func (d *Document) UpsideDown(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1B,
		0x7B,
		value,
	})

	return d
}
