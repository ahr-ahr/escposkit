package escpos

import (
	"bytes"
	"testing"
)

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
