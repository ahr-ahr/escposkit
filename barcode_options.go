package escpos

// BarcodeHeight sets the barcode height in dots.
func (d *Document) BarcodeHeight(height byte) *Document {
	if height < 1 || height > 255 {
		return d
	}

	d.addCommand([]byte{
		0x1D, 0x68, height,
	})

	return d
}

// BarcodeWidth sets the barcode module width.
func (d *Document) BarcodeWidth(width byte) *Document {
	if width < 2 || width > 6 {
		return d
	}

	d.addCommand([]byte{
		0x1D, 0x77, width,
	})

	return d
}
