package escpos

import (
	"bytes"
	"testing"
)

func TestAlign(t *testing.T) {
	tests := []struct {
		name  string
		align Alignment
		want  []byte
	}{
		{"Left", AlignLeft, []byte{0x1B, 0x61, 0x00}},
		{"Center", AlignCenter, []byte{0x1B, 0x61, 0x01}},
		{"Right", AlignRight, []byte{0x1B, 0x61, 0x02}},
		{"Invalid", Alignment(99), nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := New().Align(tc.align).Bytes()
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("Align(%d) = % X, want % X", tc.align, got, tc.want)
			}
		})
	}
}

func TestFont(t *testing.T) {
	tests := []struct {
		name string
		font FontType
		want []byte
	}{
		{
			name: "Font A",
			font: FontA,
			want: []byte{0x1B, 0x4D, 0x00},
		},
		{
			name: "Font B",
			font: FontB,
			want: []byte{0x1B, 0x4D, 0x01},
		},
		{
			name: "invalid font",
			font: FontType(2),
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New().Font(tt.font)

			if got := doc.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Font(%d) = %v, want %v", tt.font, got, tt.want)
			}
		})
	}
}