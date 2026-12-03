package escpos

import (
	"bytes"
	"testing"
)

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
