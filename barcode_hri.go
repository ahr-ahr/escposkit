package escpos

// BarcodeHRIPosition represents the position of barcode text.
type BarcodeHRIPosition byte

const (
	BarcodeHRINone   BarcodeHRIPosition = 0
	BarcodeHRITop    BarcodeHRIPosition = 1
	BarcodeHRIBottom BarcodeHRIPosition = 2
	BarcodeHRIBoth   BarcodeHRIPosition = 3
)

// BarcodeHRI sets the position of human-readable barcode text.
func (d *Document) BarcodeHRI(position BarcodeHRIPosition) *Document {
	if position > BarcodeHRIBoth {
		return d
	}

	d.addCommand([]byte{
		0x1D, 0x48, byte(position),
	})

	return d
}
