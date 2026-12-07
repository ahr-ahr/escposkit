package escpos

import (
	"bytes"
	"testing"
)

func TestCode128(t *testing.T) {
	doc := New()
	doc.Code128("123456789")

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x6B, 73, 11,
		'{', 'B',
	}

	if !bytes.HasPrefix(result, expected) {
		t.Error("expected CODE128 command with CODE128-B mode")
	}

	if !bytes.Contains(result, []byte("123456789")) {
		t.Error("expected barcode data in command")
	}
}

func TestBarcodeWithType(t *testing.T) {
	doc := New()
	doc.Barcode("HELLO", BarcodeCODE128)

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x6B, 73, 7,
		'{', 'B', 'H', 'E', 'L', 'L', 'O',
	}

	if !bytes.Equal(result, expected) {
		t.Errorf("unexpected barcode bytes: %v", result)
	}
}

func TestBarcodeInvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		barcodeType BarcodeType
	}{
		{
			name:        "empty value",
			value:       "",
			barcodeType: BarcodeCODE128,
		},
		{
			name:        "unsupported barcode type",
			value:       "12345",
			barcodeType: 99,
		},
		{
			name:        "data too long",
			value:       string(bytes.Repeat([]byte("A"), 254)),
			barcodeType: BarcodeCODE128,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Barcode(tt.value, tt.barcodeType)

			if len(doc.Bytes()) != 0 {
				t.Error("expected no commands for invalid input")
			}
		})
	}
}

func TestBarcodeMaximumDataLength(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 253))

	doc := New()
	doc.Code128(value)

	result := doc.Bytes()

	if len(result) != 259 {
		t.Errorf("expected 259 bytes, got %d", len(result))
	}

	if result[3] != 255 {
		t.Errorf("expected data length 255, got %d", result[3])
	}
}

func TestCode128EscapeBrace(t *testing.T) {
	doc := New()
	doc.Code128("A{B")

	expected := []byte{
		0x1D, 0x6B, 73, 6,
		'{', 'B',
		'A', '{', '{', 'B',
	}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Errorf(
			"expected %v, got %v",
			expected,
			doc.Bytes(),
		)
	}
}

func TestCode128InvalidCharacters(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "unicode character",
			value: "HELLO世界",
		},
		{
			name:  "control character",
			value: "HELLO\nWORLD",
		},
		{
			name:  "non printable ASCII",
			value: "HELLO\x7F",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Code128(tt.value)

			if len(doc.Bytes()) != 0 {
				t.Error("expected no commands for invalid characters")
			}
		})
	}
}

func TestCode128MaximumLengthAfterEscaping(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 251)) + "{"

	doc := New()
	doc.Code128(value)

	result := doc.Bytes()

	if len(result) != 259 {
		t.Errorf("expected 259 bytes, got %d", len(result))
	}

	if len(result) < 4 {
		t.Fatal("expected barcode command, got empty bytes")
	}

	if result[3] != 255 {
		t.Errorf("expected data length 255, got %d", result[3])
	}
}

func TestBarcodeHRI(t *testing.T) {
	tests := []struct {
		name     string
		position BarcodeHRIPosition
		expected byte
	}{
		{"none", BarcodeHRINone, 0},
		{"top", BarcodeHRITop, 1},
		{"bottom", BarcodeHRIBottom, 2},
		{"both", BarcodeHRIBoth, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.BarcodeHRI(tt.position)

			expected := []byte{0x1D, 0x48, tt.expected}

			if !bytes.Equal(doc.Bytes(), expected) {
				t.Errorf(
					"expected %v, got %v",
					expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestBarcodeHRIInvalid(t *testing.T) {
	doc := New()
	doc.BarcodeHRI(4)

	if len(doc.Bytes()) != 0 {
		t.Error("expected no command for invalid HRI position")
	}
}

func TestBarcodeHRIChaining(t *testing.T) {
	doc := New().
		BarcodeHeight(80).
		BarcodeWidth(3).
		BarcodeHRI(BarcodeHRIBottom).
		Code128("123456789")

	expected := []byte{
		0x1D, 0x68, 80,
		0x1D, 0x77, 3,
		0x1D, 0x48, 2,
		0x1D, 0x6B, 73,
	}

	if !bytes.HasPrefix(doc.Bytes(), expected) {
		t.Error("expected HRI command before barcode command")
	}
}

func TestBarcodeHeight(t *testing.T) {
	doc := New()
	doc.BarcodeHeight(80)

	expected := []byte{
		0x1D, 0x68, 80,
	}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Errorf("expected %v, got %v", expected, doc.Bytes())
	}
}

func TestBarcodeHeightInvalid(t *testing.T) {
	tests := []byte{0}

	for _, height := range tests {
		doc := New()
		doc.BarcodeHeight(height)

		if len(doc.Bytes()) != 0 {
			t.Errorf("expected no command for height %d", height)
		}
	}
}

func TestBarcodeWidth(t *testing.T) {
	doc := New()
	doc.BarcodeWidth(3)

	expected := []byte{
		0x1D, 0x77, 3,
	}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Errorf("expected %v, got %v", expected, doc.Bytes())
	}
}

func TestBarcodeWidthInvalid(t *testing.T) {
	tests := []byte{0, 1, 7, 255}

	for _, width := range tests {
		doc := New()
		doc.BarcodeWidth(width)

		if len(doc.Bytes()) != 0 {
			t.Errorf("expected no command for width %d", width)
		}
	}
}

func TestBarcodeOptionsChaining(t *testing.T) {
	doc := New().
		BarcodeHeight(80).
		BarcodeWidth(3).
		Code128("123456789")

	result := doc.Bytes()

	expectedPrefix := []byte{
		0x1D, 0x68, 80,
		0x1D, 0x77, 3,
		0x1D, 0x6B, 73,
	}

	if !bytes.HasPrefix(result, expectedPrefix) {
		t.Error("expected barcode options before CODE128 command")
	}
}