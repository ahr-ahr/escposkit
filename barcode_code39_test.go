package escpos

import (
	"bytes"
	"testing"
)

func TestCode39(t *testing.T) {
	doc := New()
	doc.Code39("HELLO123")

	result := doc.Bytes()

	expected := []byte{
		0x1D, 0x6B, 69, 8,
		'H', 'E', 'L', 'L', 'O', '1', '2', '3',
	}

	if !bytes.Equal(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestCode39ValidCharacters(t *testing.T) {
	values := []string{
		"ABC",
		"123456",
		"HELLO WORLD",
		"$12.50",
		"ITEM-01",
		"A/B+C%",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			doc := New()
			doc.Code39(value)

			if len(doc.Bytes()) == 0 {
				t.Errorf("expected barcode for valid value %q", value)
			}
		})
	}
}

func TestCode39InvalidCharacters(t *testing.T) {
	values := []string{
		"hello",
		"Hello",
		"ABC@123",
		"ABC_123",
		"ABC\n123",
		"ABCé",
		"ABC*123",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			doc := New()
			doc.Code39(value)

			if len(doc.Bytes()) != 0 {
				t.Errorf("expected no command for invalid value %q", value)
			}
		})
	}
}

func TestCode39EmptyValue(t *testing.T) {
	doc := New()
	doc.Code39("")

	if len(doc.Bytes()) != 0 {
		t.Error("expected no command for empty value")
	}
}

func TestCode39MaximumLength(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 255))

	doc := New()
	doc.Code39(value)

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

func TestCode39TooLong(t *testing.T) {
	value := string(bytes.Repeat([]byte("A"), 256))

	doc := New()
	doc.Code39(value)

	if len(doc.Bytes()) != 0 {
		t.Error("expected no command for value exceeding maximum length")
	}
}
