package escpos

import (
	"bytes"
	"testing"
)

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
