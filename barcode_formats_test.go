package escpos

import (
	"bytes"
	"strings"
	"testing"
)

func TestCalculateEAN13CheckDigit(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected byte
	}{
		{
			name:     "standard EAN13 example",
			value:    "400638133393",
			expected: 1,
		},
		{
			name:     "all zeros",
			value:    "000000000000",
			expected: 0,
		},
		{
			name:     "another valid example",
			value:    "590123412345",
			expected: 7,
		},
		{
			name:     "invalid length",
			value:    "12345",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateEAN13CheckDigit(tt.value)

			if result != tt.expected {
				t.Errorf("expected check digit %d, got %d",
					tt.expected, result)
			}
		})
	}
}

func TestValidateEAN13(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{
			name:  "valid EAN13",
			value: "4006381333931",
			valid: true,
		},
		{
			name:  "valid all zeros",
			value: "0000000000000",
			valid: true,
		},
		{
			name:  "invalid check digit",
			value: "4006381333932",
			valid: false,
		},
		{
			name:  "too short",
			value: "400638133393",
			valid: false,
		},
		{
			name:  "too long",
			value: "40063813339312",
			valid: false,
		},
		{
			name:  "contains letters",
			value: "40063813339A1",
			valid: false,
		},
		{
			name:  "contains spaces",
			value: "40063813339 1",
			valid: false,
		},
		{
			name:  "empty value",
			value: "",
			valid: false,
		},
		{
			name:  "contains unicode digits",
			value: "40063813339１",
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateEAN13(tt.value)

			if result != tt.valid {
				t.Errorf("expected valid=%t, got %t",
					tt.valid, result)
			}
		})
	}
}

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

func TestCalculateEAN8CheckDigit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  byte
	}{
		{
			name:  "valid EAN-8 example",
			input: "9638507",
			want:  4,
		},
		{
			name:  "all zeros",
			input: "0000000",
			want:  0,
		},
		{
			name:  "another EAN-8 example",
			input: "1234567",
			want:  0,
		},
		{
			name:  "invalid length",
			input: "123456",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateEAN8CheckDigit(tt.input)

			if got != tt.want {
				t.Errorf(
					"calculateEAN8CheckDigit(%q) = %d, want %d",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestValidateEAN8(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid EAN-8",
			input: "96385074",
			want:  true,
		},
		{
			name:  "all zeros",
			input: "00000000",
			want:  true,
		},
		{
			name:  "invalid check digit",
			input: "96385075",
			want:  false,
		},
		{
			name:  "too short",
			input: "9638507",
			want:  false,
		},
		{
			name:  "too long",
			input: "963850741",
			want:  false,
		},
		{
			name:  "contains letters",
			input: "9638507A",
			want:  false,
		},
		{
			name:  "contains spaces",
			input: "9638 074",
			want:  false,
		},
		{
			name:  "empty value",
			input: "",
			want:  false,
		},
		{
			name:  "contains unicode digits",
			input: "963850７",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateEAN8(tt.input)

			if got != tt.want {
				t.Errorf(
					"validateEAN8(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestEAN8Command(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{
			name:  "7 digits with automatic check digit",
			input: "9638507",
			want:  []byte{0x1D, 0x6B, 68, 8, '9', '6', '3', '8', '5', '0', '7', '4'},
		},
		{
			name:  "8 digits with valid check digit",
			input: "96385074",
			want:  []byte{0x1D, 0x6B, 68, 8, '9', '6', '3', '8', '5', '0', '7', '4'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.EAN8(tt.input)

			if got := doc.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("EAN8(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestEAN8InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "too short", input: "123456"},
		{name: "too long", input: "123456789"},
		{name: "contains letters", input: "9638507A"},
		{name: "contains spaces", input: "9638 074"},
		{name: "invalid check digit", input: "96385075"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.EAN8(tt.input)

			if got := doc.Bytes(); len(got) != 0 {
				t.Errorf("EAN8(%q) generated unexpected command: %v", tt.input, got)
			}
		})
	}
}

func TestCalculateUPCACheckDigit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  byte
	}{
		{
			name:  "valid UPC-A example",
			input: "03600029145",
			want:  2,
		},
		{
			name:  "all zeros",
			input: "00000000000",
			want:  0,
		},
		{
			name:  "another UPC-A example",
			input: "12345678901",
			want:  2,
		},
		{
			name:  "invalid length",
			input: "1234567890",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateUPCACheckDigit(tt.input)

			if got != tt.want {
				t.Errorf(
					"calculateUPCACheckDigit(%q) = %d, want %d",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestValidateUPCA(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid UPC-A",
			input: "036000291452",
			want:  true,
		},
		{
			name:  "all zeros",
			input: "000000000000",
			want:  true,
		},
		{
			name:  "invalid check digit",
			input: "036000291453",
			want:  false,
		},
		{
			name:  "too short",
			input: "03600029145",
			want:  false,
		},
		{
			name:  "too long",
			input: "0360002914523",
			want:  false,
		},
		{
			name:  "contains letters",
			input: "03600029145A",
			want:  false,
		},
		{
			name:  "contains spaces",
			input: "03600 291452",
			want:  false,
		},
		{
			name:  "empty value",
			input: "",
			want:  false,
		},
		{
			name:  "contains unicode digits",
			input: "03600029145２",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateUPCA(tt.input)

			if got != tt.want {
				t.Errorf(
					"validateUPCA(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestUPCACommand(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{
			name:  "11 digits with automatic check digit",
			input: "03600029145",
			want: []byte{
				0x1D, 0x6B, 65, 12,
				'0', '3', '6', '0', '0', '0',
				'2', '9', '1', '4', '5', '2',
			},
		},
		{
			name:  "12 digits with valid check digit",
			input: "036000291452",
			want: []byte{
				0x1D, 0x6B, 65, 12,
				'0', '3', '6', '0', '0', '0',
				'2', '9', '1', '4', '5', '2',
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.UPCA(tt.input)

			if got := doc.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("UPCA(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestUPCAInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "too short", input: "0360002914"},
		{name: "too long", input: "0360002914523"},
		{name: "contains letters", input: "0360002914A"},
		{name: "contains spaces", input: "03600 29145"},
		{name: "invalid check digit", input: "036000291453"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.UPCA(tt.input)

			if got := doc.Bytes(); len(got) != 0 {
				t.Errorf("UPCA(%q) generated unexpected command: %v", tt.input, got)
			}
		})
	}
}

func TestValidateITF(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid even digits",
			input: "123456",
			want:  true,
		},
		{
			name:  "two digits",
			input: "12",
			want:  true,
		},
		{
			name:  "all zeros",
			input: "000000",
			want:  true,
		},
		{
			name:  "empty input",
			input: "",
			want:  false,
		},
		{
			name:  "odd number of digits",
			input: "12345",
			want:  false,
		},
		{
			name:  "contains letters",
			input: "1234AB",
			want:  false,
		},
		{
			name:  "contains spaces",
			input: "123 456",
			want:  false,
		},
		{
			name:  "contains special characters",
			input: "12-456",
			want:  false,
		},
		{
			name:  "maximum length",
			input: strings.Repeat("12", 127),
			want:  true,
		},
		{
			name:  "exceeds maximum length",
			input: strings.Repeat("12", 128),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidITF(tt.input)

			if got != tt.want {
				t.Errorf(
					"isValidITF(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestITFCommand(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{
			name:  "valid ITF",
			input: "123456",
			want: []byte{
				0x1D, 0x6B, 70, 6,
				'1', '2', '3', '4', '5', '6',
			},
		},
		{
			name:  "two digits",
			input: "12",
			want: []byte{
				0x1D, 0x6B, 70, 2, '1', '2',
			},
		},
		{
			name:  "all zeros",
			input: "000000",
			want: []byte{
				0x1D, 0x6B, 70, 6,
				'0', '0', '0', '0', '0', '0',
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.ITF(tt.input)

			if got := doc.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf(
					"ITF(%q) = %v, want %v",
					tt.input, got, tt.want,
				)
			}
		})
	}
}

func TestITFInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "odd length", input: "12345"},
		{name: "contains letters", input: "1234AB"},
		{name: "contains spaces", input: "12 456"},
		{name: "contains special characters", input: "12-456"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.ITF(tt.input)

			if got := doc.Bytes(); len(got) != 0 {
				t.Errorf(
					"ITF(%q) generated unexpected command: %v",
					tt.input, got,
				)
			}
		})
	}
}

func TestValidateCODABAR(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid numeric data",
			input: "A12345B",
			want:  true,
		},
		{
			name:  "valid special characters",
			input: "C123-$:/.+D",
			want:  true,
		},
		{
			name:  "valid zero data",
			input: "A0B",
			want:  true,
		},
		{
			name:  "minimum length",
			input: "AB",
			want:  true,
		},
		{
			name:  "invalid start character",
			input: "E12345B",
			want:  false,
		},
		{
			name:  "invalid stop character",
			input: "A12345E",
			want:  false,
		},
		{
			name:  "missing start character",
			input: "12345B",
			want:  false,
		},
		{
			name:  "missing stop character",
			input: "A12345",
			want:  false,
		},
		{
			name:  "contains lowercase",
			input: "A123bB",
			want:  false,
		},
		{
			name:  "contains unsupported character",
			input: "A123@B",
			want:  false,
		},
		{
			name:  "empty input",
			input: "",
			want:  false,
		},
		{
			name:  "maximum length",
			input: "A" + strings.Repeat("1", 253) + "B",
			want:  true,
		},
		{
			name:  "exceeds maximum length",
			input: "A" + strings.Repeat("1", 254) + "B",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidCODABAR(tt.input)

			if got != tt.want {
				t.Errorf(
					"isValidCODABAR(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestCODABARCommand(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{
			name:  "numeric data",
			input: "A12345B",
			want: []byte{
				0x1D, 0x6B, 71, 7,
				'A', '1', '2', '3', '4', '5', 'B',
			},
		},
		{
			name:  "special characters",
			input: "C123-$:/.+D",
			want: []byte{
				0x1D, 0x6B, 71, 11,
				'C', '1', '2', '3', '-', '$', ':', '/', '.', '+', 'D',
			},
		},
		{
			name:  "minimum length",
			input: "AB",
			want:  []byte{0x1D, 0x6B, 71, 2, 'A', 'B'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.CODABAR(tt.input)

			if got := doc.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf(
					"CODABAR(%q) = %v, want %v",
					tt.input, got, tt.want,
				)
			}
		})
	}
}

func TestCODABARInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing start", input: "12345B"},
		{name: "missing stop", input: "A12345"},
		{name: "invalid start", input: "E12345B"},
		{name: "invalid stop", input: "A12345E"},
		{name: "unsupported character", input: "A123@B"},
		{name: "lowercase", input: "A123bB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.CODABAR(tt.input)

			if got := doc.Bytes(); len(got) != 0 {
				t.Errorf(
					"CODABAR(%q) generated unexpected command: %v",
					tt.input, got,
				)
			}
		})
	}
}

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