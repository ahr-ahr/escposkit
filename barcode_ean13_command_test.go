package escpos

import (
	"bytes"
	"testing"
)

func TestEAN13With12Digits(t *testing.T) {
	doc := New()
	doc.EAN13("400638133393")

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x6B, 67, 13,
		'4', '0', '0', '6', '3', '8',
		'1', '3', '3', '3', '9', '3', '1',
	}

	if !bytes.Equal(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestEAN13With13Digits(t *testing.T) {
	doc := New()
	doc.EAN13("4006381333931")

	result := doc.Bytes()

	if len(result) != 17 {
		t.Fatalf("expected 17 bytes, got %d", len(result))
	}

	if result[3] != 13 {
		t.Errorf("expected data length 13, got %d", result[3])
	}

	if string(result[4:]) != "4006381333931" {
		t.Errorf("unexpected barcode data: %s", result[4:])
	}
}

func TestEAN13InvalidInput(t *testing.T) {
	values := []string{
		"",
		"40063813339",
		"40063813339312",
		"4006381333932",
		"40063813339A1",
		"40063813339 1",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			doc := New()
			doc.EAN13(value)

			if len(doc.Bytes()) != 0 {
				t.Errorf("expected no command for invalid value %q", value)
			}
		})
	}
}

func TestEAN13ZeroValue(t *testing.T) {
	doc := New()
	doc.EAN13("000000000000")

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x6B, 67, 13,
		'0', '0', '0', '0', '0', '0',
		'0', '0', '0', '0', '0', '0', '0',
	}

	if !bytes.Equal(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}
