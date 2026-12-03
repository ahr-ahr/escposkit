package escpos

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
