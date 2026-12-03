package escpos

// BarcodeType represents the barcode symbology.
type BarcodeType byte

const (
	BarcodeCODE128 BarcodeType = 73
	BarcodeCODE39  BarcodeType = 69
)

// Barcode appends a barcode command to the document.
func (d *Document) Barcode(value string, barcodeType BarcodeType) *Document {
	if value == "" {
		return d
	}

	var data []byte

	switch barcodeType {
	case BarcodeCODE128:
		data = []byte("{B")

		for i := 0; i < len(value); i++ {
			char := value[i]

			// CODE128-B supports ASCII characters 32-126.
			if char < 32 || char > 126 {
				return d
			}

			// Escape literal opening braces.
			if char == '{' {
				data = append(data, '{')
			}

			data = append(data, char)
		}

	case BarcodeCODE39:
		// CODE39 supports uppercase letters, digits,
		// space, and these special characters:
		// - . $ / + %
		//
		// '*' is reserved for start/stop markers and is
		// intentionally rejected as regular barcode data.
		for i := 0; i < len(value); i++ {
			char := value[i]

			valid := (char >= 'A' && char <= 'Z') ||
				(char >= '0' && char <= '9') ||
				char == ' ' ||
				char == '-' ||
				char == '.' ||
				char == '$' ||
				char == '/' ||
				char == '+' ||
				char == '%'

			if !valid {
				return d
			}

			data = append(data, char)
		}

	default:
		return d
	}

	if len(data) > 255 {
		return d
	}

	command := []byte{
		0x1D,
		0x6B,
		byte(barcodeType),
		byte(len(data)),
	}

	command = append(command, data...)
	d.addCommand(command)

	return d
}

// Code128 appends a CODE128 barcode using CODE128-B mode.
func (d *Document) Code128(value string) *Document {
	return d.Barcode(value, BarcodeCODE128)
}

// Code39 appends a CODE39 barcode to the document.
func (d *Document) Code39(value string) *Document {
	return d.Barcode(value, BarcodeCODE39)
}
