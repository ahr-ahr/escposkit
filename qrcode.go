package escpos

// QRErrorCorrection represents the QR Code error correction level.
type QRErrorCorrection byte

const (
	QRErrorCorrectionL QRErrorCorrection = 48
	QRErrorCorrectionM QRErrorCorrection = 49
	QRErrorCorrectionQ QRErrorCorrection = 50
	QRErrorCorrectionH QRErrorCorrection = 51
)

// QRCode appends a QR Code command to the document.
func (d *Document) QRCode(value string) *Document {
	return d.QRCodeWithOptions(
		value,
		6,
		QRErrorCorrectionM,
	)
}

// QRCodeWithOptions appends a QR Code command with custom options.
func (d *Document) QRCodeWithOptions(
	value string,
	size byte,
	errorCorrection QRErrorCorrection,
) *Document {
	if value == "" {
		return d
	}

	if size < 1 || size > 16 {
		return d
	}

	if errorCorrection < QRErrorCorrectionL ||
		errorCorrection > QRErrorCorrectionH {
		return d
	}

	data := []byte(value)

	if len(data) > 65532 {
		return d
	}

	// Select QR Code model 2.
	d.addCommand([]byte{
		0x1D, 0x28, 0x6B,
		0x04, 0x00,
		0x31, 0x41, 0x32, 0x00,
	})

	// Set module size.
	d.addCommand([]byte{
		0x1D, 0x28, 0x6B,
		0x03, 0x00,
		0x31, 0x43, size,
	})

	// Set error correction level.
	d.addCommand([]byte{
		0x1D, 0x28, 0x6B,
		0x03, 0x00,
		0x31, 0x45, byte(errorCorrection),
	})

	// Store QR Code data.
	length := len(data) + 3
	pL := byte(length & 0xFF)
	pH := byte(length >> 8)

	command := []byte{
		0x1D, 0x28, 0x6B,
		pL, pH,
		0x31, 0x50, 0x30,
	}

	command = append(command, data...)
	d.addCommand(command)

	// Print the stored QR Code.
	d.addCommand([]byte{
		0x1D, 0x28, 0x6B,
		0x03, 0x00,
		0x31, 0x51, 0x30,
	})

	return d
}
