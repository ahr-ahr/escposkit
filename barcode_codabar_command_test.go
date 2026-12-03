package escpos

import (
	"bytes"
	"testing"
)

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
