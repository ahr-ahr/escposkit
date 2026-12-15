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

func TestKeyValueCodePageAndRuneWidth(t *testing.T) {
	// "Kopi ×2" = 7 runes, "€5" = 2 runes, width = 12 -> 3 spaces padding
	doc := New().
		CodePage(CodePageWPC1252).
		KeyValue("Kopi ×2", "€5", 12)

	// ESC t 16 + "Kopi " + 0xD7 ('×') + "2   " + 0x80 ('€') + "5"
	want := []byte{
		0x1B, 0x74, 0x10,
		'K', 'o', 'p', 'i', ' ', 0xD7, '2',
		' ', ' ', ' ',
		0x80, '5',
	}

	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("KeyValue() = %v, want %v", got, want)
	}
}

func TestColumnsCodePageAndRuneWidth(t *testing.T) {
	// width = 12, 2 cols -> colWidth = 6
	// "Kopi×2" = 6 runes (exact fit, no mid-rune truncation), "€5" = last col
	doc := New().
		CodePage(CodePageWPC1252).
		Columns(12, "Kopi×2", "€5")

	want := []byte{
		0x1B, 0x74, 0x10,
		'K', 'o', 'p', 'i', 0xD7, '2',
		0x80, '5',
	}

	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("Columns() = %v, want %v", got, want)
	}
}

func TestDoubleStrike(t *testing.T) {
	doc := New().DoubleStrike(true).DoubleStrike(false)
	want := []byte{
		0x1B, 0x47, 0x01,
		0x1B, 0x47, 0x00,
	}

	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("DoubleStrike() = %v, want %v", got, want)
	}
}

func TestRotate90(t *testing.T) {
	doc := New().Rotate90(true).Rotate90(false)
	want := []byte{
		0x1B, 0x56, 0x01,
		0x1B, 0x56, 0x00,
	}

	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("Rotate90() = %v, want %v", got, want)
	}
}

func TestUpsideDown(t *testing.T) {
	doc := New().UpsideDown(true).UpsideDown(false)
	want := []byte{
		0x1B, 0x7B, 0x01,
		0x1B, 0x7B, 0x00,
	}

	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("UpsideDown() = %v, want %v", got, want)
	}
}
