package escpos

import (
	"bytes"
	"testing"
)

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
