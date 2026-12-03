package escpos

// FontSize sets the character width and height multiplier.
// Valid values are 1 through 8.
func (d *Document) FontSize(width, height byte) *Document {
	if width < 1 || width > 8 || height < 1 || height > 8 {
		return d
	}

	value := (width - 1) | ((height - 1) << 4)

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
