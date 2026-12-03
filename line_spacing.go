package escpos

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
