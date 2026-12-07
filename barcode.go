package escpos

// BarcodeType represents the barcode symbology.
type BarcodeType byte

const (
	BarcodeUPCA    BarcodeType = 65
	BarcodeEAN13   BarcodeType = 67
	BarcodeEAN8    BarcodeType = 68
	BarcodeCODE39  BarcodeType = 69
	BarcodeITF     BarcodeType = 70
	BarcodeCODABAR BarcodeType = 71
	BarcodeCODE128 BarcodeType = 73
)

// BarcodeHRIPosition represents the position of barcode text.
type BarcodeHRIPosition byte

const (
	BarcodeHRINone   BarcodeHRIPosition = 0
	BarcodeHRITop    BarcodeHRIPosition = 1
	BarcodeHRIBottom BarcodeHRIPosition = 2
	BarcodeHRIBoth   BarcodeHRIPosition = 3
)

// BarcodeHeight sets the barcode height in dots.
func (d *Document) BarcodeHeight(height byte) *Document {
	if height == 0 {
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

// Barcode appends a barcode command to the document.
func (d *Document) Barcode(value string, barcodeType BarcodeType) *Document {
	if value == "" {
		return d
	}

	var data []byte

	switch barcodeType {
	case BarcodeCODE128:
		// CODE128-B supports printable ASCII characters 32-126.
		// The barcode data starts with the "{B" prefix to
		// select CODE128-B mode.
		//
		// Literal opening braces '{' must be escaped by
		// doubling them to '{{'.
		//
		// The encoded data length must not exceed 255 bytes.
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

	case BarcodeEAN13:
		// EAN-13 supports exactly 12 or 13 numeric digits.
		// The first 12 digits represent the barcode data.
		// The 13th digit is the check digit.
		//
		// For 12-digit input, the check digit is calculated
		// automatically.
		//
		// For 13-digit input, the check digit is validated
		// before generating the barcode command.
		if len(value) != 12 && len(value) != 13 {
			return d
		}

		for i := 0; i < len(value); i++ {
			if value[i] < '0' || value[i] > '9' {
				return d
			}
		}

		if len(value) == 12 {
			checkDigit := calculateEAN13CheckDigit(value)
			value += string([]byte{'0' + checkDigit})
		} else if !validateEAN13(value) {
			return d
		}

		data = []byte(value)

	case BarcodeEAN8:
		// EAN-8 supports exactly 7 or 8 numeric digits.
		// The first 7 digits represent the barcode data.
		// The 8th digit is the check digit.
		//
		// For 7-digit input, the check digit is calculated
		// automatically.
		//
		// For 8-digit input, the check digit is validated
		// before generating the barcode command.
		if len(value) != 7 && len(value) != 8 {
			return d
		}

		for i := 0; i < len(value); i++ {
			if value[i] < '0' || value[i] > '9' {
				return d
			}
		}

		if len(value) == 7 {
			checkDigit := calculateEAN8CheckDigit(value)
			value += string([]byte{'0' + checkDigit})
		} else if !validateEAN8(value) {
			return d
		}

		data = []byte(value)

	case BarcodeUPCA:
		// UPC-A supports exactly 11 or 12 numeric digits.
		// The first 11 digits represent the barcode data.
		// The 12th digit is the check digit.
		//
		// For 11-digit input, the check digit is calculated
		// automatically.
		//
		// For 12-digit input, the check digit is validated
		// before generating the barcode command.
		if len(value) != 11 && len(value) != 12 {
			return d
		}

		for i := 0; i < len(value); i++ {
			if value[i] < '0' || value[i] > '9' {
				return d
			}
		}

		if len(value) == 11 {
			checkDigit := calculateUPCACheckDigit(value)
			value += string([]byte{'0' + checkDigit})
		} else if !validateUPCA(value) {
			return d
		}

		data = []byte(value)

	case BarcodeITF:
		// ITF supports numeric digits only.
		// The data length must be even because digits
		// are encoded in pairs.
		//
		// The maximum data length is 255 bytes.
		if !isValidITF(value) {
			return d
		}

		data = []byte(value)

	case BarcodeCODABAR:
		// CODABAR requires a start and stop character:
		// A, B, C, or D.
		//
		// Supported data characters:
		// 0-9, -, $, :, /, ., +
		//
		// The total encoded data length must not exceed
		// 255 bytes.
		if !isValidCODABAR(value) {
			return d
		}

		data = []byte(value)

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

// EAN13 appends an EAN-13 barcode to the document.
func (d *Document) EAN13(value string) *Document {
	return d.Barcode(value, BarcodeEAN13)
}

// EAN8 appends an EAN-8 barcode to the document.
func (d *Document) EAN8(value string) *Document {
	return d.Barcode(value, BarcodeEAN8)
}

// UPCA appends a UPC-A barcode to the document.
func (d *Document) UPCA(value string) *Document {
	return d.Barcode(value, BarcodeUPCA)
}

// ITF appends an Interleaved 2 of 5 barcode to the document.
func (d *Document) ITF(value string) *Document {
	return d.Barcode(value, BarcodeITF)
}

// CODABAR appends a CODABAR barcode to the document.
func (d *Document) CODABAR(value string) *Document {
	return d.Barcode(value, BarcodeCODABAR)
}