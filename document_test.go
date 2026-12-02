package escpos

import (
	"bytes"
	"testing"
)

func TestNewDocument(t *testing.T) {
	doc := New()

	if doc == nil {
		t.Fatal("expected document, got nil")
	}

	if len(doc.commands) != 0 {
		t.Fatalf("expected empty commands, got %d", len(doc.commands))
	}
}

func TestText(t *testing.T) {
	doc := New()

	doc.Text("HELLO")

	expected := []byte("HELLO")
	actual := doc.Bytes()

	if !bytes.Equal(actual, expected) {
		t.Fatalf("expected % X, got % X", expected, actual)
	}
}

func TestNewLine(t *testing.T) {
	doc := New()

	doc.NewLine()

	expected := []byte{0x0A}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf("expected % X, got % X", expected, doc.Bytes())
	}
}

func TestFeed(t *testing.T) {
	doc := New()

	doc.Feed(3)

	expected := []byte{0x1B, 0x64, 0x03}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf("expected % X, got % X", expected, doc.Bytes())
	}
}

func TestDocumentChaining(t *testing.T) {
	doc := New()

	doc.Text("HELLO").
		NewLine().
		Text("ESCPosKit")

	expected := []byte("HELLO\nESCPosKit")

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf("expected % X, got % X", expected, doc.Bytes())
	}
}

func TestInitialize(t *testing.T) {
	doc := New()

	doc.Initialize()

	expected := []byte{0x1B, 0x40}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf("expected % X, got % X", expected, doc.Bytes())
	}
}

func TestAlignment(t *testing.T) {
	tests := []struct {
		name      string
		alignment Alignment
		expected  []byte
	}{
		{
			name:      "left",
			alignment: AlignLeft,
			expected:  []byte{0x1B, 0x61, 0x00},
		},
		{
			name:      "center",
			alignment: AlignCenter,
			expected:  []byte{0x1B, 0x61, 0x01},
		},
		{
			name:      "right",
			alignment: AlignRight,
			expected:  []byte{0x1B, 0x61, 0x02},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Align(tt.alignment)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestBold(t *testing.T) {
	tests := []struct {
		name     string
		enabled  bool
		expected []byte
	}{
		{
			name:     "bold enabled",
			enabled:  true,
			expected: []byte{0x1B, 0x45, 0x01},
		},
		{
			name:     "bold disabled",
			enabled:  false,
			expected: []byte{0x1B, 0x45, 0x00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Bold(tt.enabled)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestUnderline(t *testing.T) {
	tests := []struct {
		name     string
		enabled  bool
		expected []byte
	}{
		{
			name:     "underline enabled",
			enabled:  true,
			expected: []byte{0x1B, 0x2D, 0x01},
		},
		{
			name:     "underline disabled",
			enabled:  false,
			expected: []byte{0x1B, 0x2D, 0x00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Underline(tt.enabled)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestFontSizeInvalid(t *testing.T) {
	tests := []struct {
		name   string
		width  byte
		height byte
	}{
		{"zero width", 0, 1},
		{"zero height", 1, 0},
		{"width too large", 9, 1},
		{"height too large", 1, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.FontSize(tt.width, tt.height)

			if len(doc.Bytes()) != 0 {
				t.Fatalf("expected no command, got % X", doc.Bytes())
			}
		})
	}
}

func TestFontSize(t *testing.T) {
	tests := []struct {
		name     string
		width    byte
		height   byte
		expected []byte
	}{
		{
			name:     "normal size",
			width:    1,
			height:   1,
			expected: []byte{0x1D, 0x21, 0x00},
		},
		{
			name:     "double width and height",
			width:    2,
			height:   2,
			expected: []byte{0x1D, 0x21, 0x11},
		},
		{
			name:     "double width",
			width:    2,
			height:   1,
			expected: []byte{0x1D, 0x21, 0x01},
		},
		{
			name:     "double height",
			width:    1,
			height:   2,
			expected: []byte{0x1D, 0x21, 0x10},
		},
		{
			name:     "maximum size",
			width:    8,
			height:   8,
			expected: []byte{0x1D, 0x21, 0x77},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.FontSize(tt.width, tt.height)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestNormalSize(t *testing.T) {
	doc := New()
	doc.NormalSize()

	expected := []byte{
		0x1D,
		0x21,
		0x00,
	}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf(
			"expected % X, got % X",
			expected,
			doc.Bytes(),
		)
	}
}

func TestInvert(t *testing.T) {
	tests := []struct {
		name     string
		enabled  bool
		expected []byte
	}{
		{
			name:     "invert enabled",
			enabled:  true,
			expected: []byte{0x1D, 0x42, 0x01},
		},
		{
			name:     "invert disabled",
			enabled:  false,
			expected: []byte{0x1D, 0x42, 0x00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Invert(tt.enabled)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestCharacterSpacing(t *testing.T) {
	tests := []struct {
		name     string
		spacing  byte
		expected []byte
	}{
		{
			name:     "no spacing",
			spacing:  0,
			expected: []byte{0x1B, 0x20, 0x00},
		},
		{
			name:     "small spacing",
			spacing:  5,
			expected: []byte{0x1B, 0x20, 0x05},
		},
		{
			name:     "large spacing",
			spacing:  10,
			expected: []byte{0x1B, 0x20, 0x0A},
		},
		{
			name:     "maximum spacing",
			spacing:  255,
			expected: []byte{0x1B, 0x20, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.CharacterSpacing(tt.spacing)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestLineSpacing(t *testing.T) {
	tests := []struct {
		name     string
		spacing  byte
		expected []byte
	}{
		{
			name:     "small spacing",
			spacing:  30,
			expected: []byte{0x1B, 0x33, 0x1E},
		},
		{
			name:     "large spacing",
			spacing:  40,
			expected: []byte{0x1B, 0x33, 0x28},
		},
		{
			name:     "zero spacing",
			spacing:  0,
			expected: []byte{0x1B, 0x33, 0x00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.LineSpacing(tt.spacing)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestCut(t *testing.T) {
	tests := []struct {
		name     string
		cutType  CutType
		expected []byte
	}{
		{
			name:     "full cut",
			cutType:  CutFull,
			expected: []byte{0x1D, 0x56, 0x00},
		},
		{
			name:     "partial cut",
			cutType:  CutPartial,
			expected: []byte{0x1D, 0x56, 0x01},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Cut(tt.cutType)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestCutInvalidType(t *testing.T) {
	doc := New()
	doc.Cut(CutType(255))

	if len(doc.Bytes()) != 0 {
		t.Fatalf("expected no command, got % X", doc.Bytes())
	}
}

func TestFeedAndCut(t *testing.T) {
	tests := []struct {
		name     string
		lines    byte
		cutType  CutType
		expected []byte
	}{
		{
			name:    "feed three lines and full cut",
			lines:   3,
			cutType: CutFull,
			expected: []byte{
				0x1B, 0x64, 0x03,
				0x1D, 0x56, 0x00,
			},
		},
		{
			name:    "feed five lines and partial cut",
			lines:   5,
			cutType: CutPartial,
			expected: []byte{
				0x1B, 0x64, 0x05,
				0x1D, 0x56, 0x01,
			},
		},
		{
			name:    "cut without feeding",
			lines:   0,
			cutType: CutFull,
			expected: []byte{
				0x1D, 0x56, 0x00,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.FeedAndCut(tt.lines, tt.cutType)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected % X, got % X",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

// Integration Test Commands
func TestReceiptSequence(t *testing.T) {
	doc := New()

	doc.Initialize().
		Align(AlignCenter).
		Bold(true).
		Text("TOKO ESCPOS").
		NewLine().
		Bold(false).
		Align(AlignLeft).
		Text("Total: Rp10.000").
		NewLine().
		FeedAndCut(3, CutPartial)

	expected := []byte{
		0x1B, 0x40, // Initialize
		0x1B, 0x61, 0x01, // Center
		0x1B, 0x45, 0x01, // Bold ON
		'T', 'O', 'K', 'O', ' ', 'E', 'S', 'C', 'P', 'O', 'S',
		0x0A, // NewLine
		0x1B, 0x45, 0x00, // Bold OFF
		0x1B, 0x61, 0x00, // Left
		'T', 'o', 't', 'a', 'l', ':', ' ',
		'R', 'p', '1', '0', '.', '0', '0', '0',
		0x0A, // NewLine
		0x1B, 0x64, 0x03, // Feed 3 lines
		0x1D, 0x56, 0x01, // Partial cut
	}

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf(
			"expected:\n% X\ngot:\n% X",
			expected,
			doc.Bytes(),
		)
	}
}