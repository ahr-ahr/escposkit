package escpos

import (
	"bytes"
	"testing"
)

func TestCodePage_Commands(t *testing.T) {
	tests := []struct {
		name     string
		cp       CodePage
		expected []byte
	}{
		{"PC437", CodePagePC437, []byte{0x1B, 0x74, 0x00}},
		{"WPC1252", CodePageWPC1252, []byte{0x1B, 0x74, 0x10}},
		{"PC858", CodePagePC858, []byte{0x1B, 0x74, 0x13}},
		{"UTF8", CodePageUTF8, []byte{}},
		{"Invalid", CodePage(99), []byte{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New().CodePage(tt.cp)
			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf("expected % X, got % X", tt.expected, doc.Bytes())
			}
		})
	}
}

func TestCodePage_Encoding(t *testing.T) {
	tests := []struct {
		name     string
		cp       CodePage
		input    string
		expected []byte
	}{
		{
			name:     "UTF8 passthrough",
			cp:       CodePageUTF8,
			input:    "×€",
			expected: []byte("×€"),
		},
		{
			name:     "WPC1252 ASCII, Latin-1, extra, and fallback",
			cp:       CodePageWPC1252,
			input:    "A×€🚀",
			expected: []byte{0x1B, 0x74, 0x10, 'A', 0xD7, 0x80, '?'},
		},
		{
			name:     "PC858 mapped and fallback",
			cp:       CodePagePC858,
			input:    "×€🚀",
			expected: []byte{0x1B, 0x74, 0x13, 0x9E, 0xD5, '?'},
		},
		{
			name:     "PC437 mapped and fallback",
			cp:       CodePagePC437,
			input:    "£±🚀",
			expected: []byte{0x1B, 0x74, 0x00, 0x9C, 0xF1, '?'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New().CodePage(tt.cp).Text(tt.input)
			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf("expected % X, got % X", tt.expected, doc.Bytes())
			}
		})
	}
}

func TestCodePage_TableIntegration(t *testing.T) {
	doc := New().CodePage(CodePageWPC1252)
	doc.NewTable(Column{Width: 8, Align: AlignLeft}).Row("600ml ×3")

	expected := []byte{0x1B, 0x74, 0x10, '6', '0', '0', 'm', 'l', ' ', 0xD7, '3', '\n'}
	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf("expected % X, got % X", expected, doc.Bytes())
	}
}