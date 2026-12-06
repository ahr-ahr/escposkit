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