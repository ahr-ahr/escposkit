package escpos

// Text appends plain text to the document.
func (d *Document) Text(value string) *Document {
	d.addCommand(d.encodeText(value))
	return d
}

// TextLn appends plain text followed by a line feed.
func (d *Document) TextLn(value string) *Document {
	return d.Text(value).NewLine()
}


// NewLine appends a line feed command.
func (d *Document) NewLine() *Document {
	d.addCommand([]byte{0x0A})
	return d
}

// Feed advances the paper by the specified number of lines.
func (d *Document) Feed(lines byte) *Document {
	if lines == 0 {
		return d
	}

	d.addCommand([]byte{0x1B, 0x64, lines})
	return d
}
