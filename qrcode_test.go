package escpos

import (
	"bytes"
	"testing"
)

func TestQRCode(t *testing.T) {
	doc := New()
	doc.QRCode("https://example.com")

	result := doc.Bytes()

	if len(result) == 0 {
		t.Fatal("expected QR Code commands, got empty bytes")
	}

	expected := []byte{
		0x1D, 0x28, 0x6B, 0x04, 0x00,
		0x31, 0x41, 0x32, 0x00,
	}

	if !bytes.HasPrefix(result, expected) {
		t.Errorf("expected QR Code model command at beginning")
	}
}

func TestQRCodeWithOptions(t *testing.T) {
	doc := New()
	doc.QRCodeWithOptions(
		"HELLO",
		8,
		QRErrorCorrectionH,
	)

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x28, 0x6B, 0x03, 0x00,
		0x31, 0x43, 8,
	}

	if !bytes.Contains(result, expected) {
		t.Errorf("expected custom QR Code size command")
	}

	expected = []byte{
		0x1D, 0x28, 0x6B, 0x03, 0x00,
		0x31, 0x45, byte(QRErrorCorrectionH),
	}

	if !bytes.Contains(result, expected) {
		t.Errorf("expected custom error correction command")
	}
}

func TestQRCodeInvalidInput(t *testing.T) {
	tests := []struct {
		name            string
		value           string
		size            byte
		errorCorrection QRErrorCorrection
	}{
		{
			name:            "empty value",
			value:           "",
			size:            6,
			errorCorrection: QRErrorCorrectionM,
		},
		{
			name:            "invalid size",
			value:           "HELLO",
			size:            0,
			errorCorrection: QRErrorCorrectionM,
		},
		{
			name:            "invalid error correction",
			value:           "HELLO",
			size:            6,
			errorCorrection: 99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.QRCodeWithOptions(
				tt.value,
				tt.size,
				tt.errorCorrection,
			)

			if len(doc.Bytes()) != 0 {
				t.Error("expected no commands for invalid input")
			}
		})
	}
}

func TestQRCodeDataStorage(t *testing.T) {
	value := "HELLO"
	doc := New()
	doc.QRCode(value)

	result := doc.Bytes()

	if !bytes.Contains(result, []byte(value)) {
		t.Error("expected QR Code data to be stored in command")
	}
}

func TestQRCodeMaximumDataLength(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 65532))

	doc := New()
	doc.QRCode(value)

	result := doc.Bytes()

	if len(result) == 0 {
		t.Fatal("expected QR Code commands, got empty bytes")
	}

	if !bytes.Contains(result, []byte(value)) {
		t.Error("expected maximum QR Code data to be stored")
	}
}

func TestQRCodeExceedsMaximumDataLength(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 65533))

	doc := New()
	doc.QRCode(value)

	if len(doc.Bytes()) != 0 {
		t.Error("expected no commands for oversized QR Code data")
	}
}

func TestQRCodeStoreDataLength(t *testing.T) {
	value := "HELLO"
	doc := New()
	doc.QRCode(value)

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x28, 0x6B,
		0x08, 0x00,
		0x31, 0x50, 0x30,
		'H', 'E', 'L', 'L', 'O',
	}

	if !bytes.Contains(result, expected) {
		t.Errorf("expected QR Code store data command with correct length")
	}
}

func TestQRCodePrintCommand(t *testing.T) {
	doc := New()
	doc.QRCode("HELLO")

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x28, 0x6B,
		0x03, 0x00,
		0x31, 0x51, 0x30,
	}

	if !bytes.Contains(result, expected) {
		t.Error("expected QR Code print command")
	}
}

func TestQRCodeDataLengthLittleEndian(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 256))

	doc := New()
	doc.QRCode(value)

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x28, 0x6B,
		0x03, 0x01,
		0x31, 0x50, 0x30,
	}

	if !bytes.Contains(result, expected) {
		t.Error("expected QR Code data length to use little-endian encoding")
	}
}
