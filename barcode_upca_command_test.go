package escpos

import (
	"bytes"
	"testing"
)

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
