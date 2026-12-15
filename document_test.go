package escpos

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type errWriter struct {
	failAfter int
	written   int
	err       error
}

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
			expected: []byte{0x1D, 0x21, 0x10},
		},
		{
			name:     "double height",
			width:    1,
			height:   2,
			expected: []byte{0x1D, 0x21, 0x01},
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

// Integration Test Commands Basic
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
		0x0A,             // NewLine
		0x1B, 0x45, 0x00, // Bold OFF
		0x1B, 0x61, 0x00, // Left
		'T', 'o', 't', 'a', 'l', ':', ' ',
		'R', 'p', '1', '0', '.', '0', '0', '0',
		0x0A,             // NewLine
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

func TestSeparator(t *testing.T) {
	tests := []struct {
		name     string
		char     byte
		length   int
		expected []byte
	}{
		{
			name:     "equal separator",
			char:     '=',
			length:   5,
			expected: []byte("====="),
		},
		{
			name:     "dash separator",
			char:     '-',
			length:   3,
			expected: []byte("---"),
		},
		{
			name:     "zero length",
			char:     '=',
			length:   0,
			expected: []byte{},
		},
		{
			name:     "negative length",
			char:     '=',
			length:   -5,
			expected: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Separator(tt.char, tt.length)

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

func TestKeyValue(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    string
		width    int
		expected []byte
	}{
		{
			name:     "normal key value",
			key:      "Subtotal",
			value:    "Rp10.000",
			width:    32,
			expected: []byte("Subtotal                Rp10.000"),
		},
		{
			name:     "exact width",
			key:      "Total",
			value:    "100",
			width:    8,
			expected: []byte("Total100"),
		},
		{
			name:     "content exceeds width",
			key:      "LongLabel",
			value:    "123456",
			width:    10,
			expected: []byte("LongLabel123456"),
		},
		{
			name:     "zero width",
			key:      "Total",
			value:    "100",
			width:    0,
			expected: []byte{},
		},
		{
			name:     "negative width",
			key:      "Total",
			value:    "100",
			width:    -1,
			expected: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.KeyValue(tt.key, tt.value, tt.width)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected %q, got %q",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestColumns(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		values   []string
		expected []byte
	}{
		{
			name:     "three columns",
			width:    30,
			values:   []string{"QTY", "ITEM", "PRICE"},
			expected: []byte("QTY       ITEM      PRICE"),
		},
		{
			name:     "two columns",
			width:    20,
			values:   []string{"Subtotal", "10000"},
			expected: []byte("Subtotal  10000"),
		},
		{
			name:     "long column value",
			width:    12,
			values:   []string{"ABCDEFGHI", "123"},
			expected: []byte("ABCDEF123"),
		},
		{
			name:     "zero width",
			width:    0,
			values:   []string{"A", "B"},
			expected: []byte{},
		},
		{
			name:     "no values",
			width:    20,
			values:   []string{},
			expected: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.Columns(tt.width, tt.values...)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected %q, got %q",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

func TestWrapText(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		width    int
		expected []byte
	}{
		{
			name:     "normal wrapping",
			value:    "Thermal Printer ESC POS Bluetooth",
			width:    16,
			expected: []byte("Thermal Printer\nESC POS\nBluetooth"),
		},
		{
			name:     "single line",
			value:    "Hello World",
			width:    20,
			expected: []byte("Hello World"),
		},
		{
			name:     "multiple spaces",
			value:    "Hello    World",
			width:    11,
			expected: []byte("Hello World"),
		},
		{
			name:     "long word",
			value:    "SuperLongWord",
			width:    5,
			expected: []byte("SuperLongWord"),
		},
		{
			name:     "empty text",
			value:    "",
			width:    10,
			expected: []byte{},
		},
		{
			name:     "zero width",
			value:    "Hello World",
			width:    0,
			expected: []byte{},
		},
		{
			name:     "negative width",
			value:    "Hello World",
			width:    -1,
			expected: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New()
			doc.WrapText(tt.value, tt.width)

			if !bytes.Equal(doc.Bytes(), tt.expected) {
				t.Fatalf(
					"expected %q, got %q",
					tt.expected,
					doc.Bytes(),
				)
			}
		})
	}
}

// Integration Test Receipt Formatting
func TestReceiptFormatting(t *testing.T) {
	doc := New()

	doc.Align(AlignCenter).
		Text("MY STORE").
		NewLine().
		Separator('=', 32).
		NewLine().
		Align(AlignLeft).
		Columns(32, "QTY", "ITEM", "PRICE").
		NewLine().
		KeyValue("Subtotal", "Rp10.000", 32).
		NewLine().
		KeyValue("Total", "Rp10.000", 32).
		NewLine().
		Separator('-', 32).
		NewLine().
		WrapText("Thank you for shopping with us", 16)

	expected := []byte{
		0x1B, 0x61, 0x01,
	}
	expected = append(expected, []byte("MY STORE\n")...)
	expected = append(expected, []byte("================================\n")...)
	expected = append(expected, []byte{
		0x1B, 0x61, 0x00,
	}...)
	expected = append(expected, []byte("QTY       ITEM      PRICE\n")...)
	expected = append(expected, []byte("Subtotal                Rp10.000\n")...)
	expected = append(expected, []byte("Total                   Rp10.000\n")...)
	expected = append(expected, []byte("--------------------------------\n")...)
	expected = append(expected, []byte("Thank you for\nshopping with us")...)

	if !bytes.Equal(doc.Bytes(), expected) {
		t.Fatalf(
			"expected:\n%q\ngot:\n%q",
			expected,
			doc.Bytes(),
		)
	}
}

func TestNewWithConfig_Invalid(t *testing.T) {
	// Zero-value Config{} biasanya gagal Validate() (misal lebar kertas 0)
	doc, err := NewWithConfig(Config{})
	if err == nil {
		t.Fatal("expected error for invalid config, got nil")
	}
	if doc != nil {
		t.Fatalf("expected nil document on error, got %v", doc)
	}
}

func TestAddCommand_Empty(t *testing.T) {
	doc := New()
	doc.addCommand(nil)
	doc.addCommand([]byte{})
	doc.Text("")

	if len(doc.Bytes()) != 0 {
		t.Fatalf("expected empty bytes, got % X", doc.Bytes())
	}
}

func TestDocumentReset(t *testing.T) {
	cfg := DefaultConfig()
	doc, err := NewWithConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	doc.Initialize().
		CodePage(CodePageWPC1252).
		Text("Hello ×2").
		NewLine()

	if len(doc.Bytes()) == 0 {
		t.Fatal("expected non-empty document before Reset")
	}

	ret := doc.Reset()
	if ret != doc {
		t.Error("expected Reset to return the same document pointer")
	}

	if len(doc.Bytes()) != 0 {
		t.Errorf("expected empty document after Reset, got %v", doc.Bytes())
	}

	if doc.codePage != CodePageUTF8 {
		t.Errorf("expected codePage reset to CodePageUTF8, got %v", doc.codePage)
	}

	if doc.config != cfg {
		t.Error("expected Reset to preserve document config")
	}

	// Verify document can be reused cleanly after Reset.
	doc.Text("New")
	if !bytes.Equal(doc.Bytes(), []byte("New")) {
		t.Errorf("expected %v, got %v", []byte("New"), doc.Bytes())
	}
}

func (e *errWriter) Write(p []byte) (int, error) {
	if e.written >= e.failAfter {
		return 0, e.err
	}
	e.written += len(p)
	return len(p), nil
}

func TestDocumentWriteTo(t *testing.T) {
	// Compile-time check that *Document implements io.WriterTo.
	var _ io.WriterTo = (*Document)(nil)

	doc := New().
		Initialize().
		Text("Hello").
		NewLine()

	var buf bytes.Buffer
	n, err := doc.WriteTo(&buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := doc.Bytes()
	if n != int64(len(expected)) {
		t.Errorf("expected %d bytes written, got %d", len(expected), n)
	}

	if !bytes.Equal(buf.Bytes(), expected) {
		t.Errorf("expected %v, got %v", expected, buf.Bytes())
	}
}

func TestDocumentWriteToNilWriter(t *testing.T) {
	doc := New().Text("Hello")

	n, err := doc.WriteTo(nil)
	if err == nil {
		t.Fatal("expected error for nil writer, got nil")
	}
	if n != 0 {
		t.Errorf("expected 0 bytes written, got %d", n)
	}
}

func TestDocumentWriteToError(t *testing.T) {
	doc := New().
		Initialize(). // 2 bytes
		Text("Hello") // 5 bytes

	sentinel := errors.New("broken pipe")
	w := &errWriter{failAfter: 2, err: sentinel}

	n, err := doc.WriteTo(w)
	if !errors.Is(err, sentinel) {
		t.Errorf("expected error %v, got %v", sentinel, err)
	}
	if n != 2 {
		t.Errorf("expected 2 bytes written before error, got %d", n)
	}
}

func TestRaw(t *testing.T) {
	input := []byte{0x1B, 0x40, 0x1B, 0x61, 0x01}
	doc := New().Raw(input)

	// Mutate input slice to verify defensive copy.
	input[0] = 0xFF

	want := []byte{0x1B, 0x40, 0x1B, 0x61, 0x01}
	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("Raw() = %v, want %v", got, want)
	}
}

func TestRawEmpty(t *testing.T) {
	doc := New().Raw(nil).Raw([]byte{})

	if got := doc.Bytes(); len(got) != 0 {
		t.Errorf("expected empty bytes for empty Raw, got %v", got)
	}
}

func TestWrapTextCodePageAndRuneWidth(t *testing.T) {
	// "Kopi ×2 €5" = 10 runes -> fits in width 10 without wrapping
	doc := New().
		CodePage(CodePageWPC1252).
		WrapText("Kopi ×2 €5", 10)

	want := []byte{
		0x1B, 0x74, 0x10,
		'K', 'o', 'p', 'i', ' ', 0xD7, '2', ' ', 0x80, '5',
	}

	if got := doc.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("WrapText() = %v, want %v", got, want)
	}
}

func TestNew58mmAndNew80mm(t *testing.T) {
	d58 := New58mm()
	if d58.Config() != Config58mm() {
		t.Errorf("New58mm().Config() = %+v, want %+v", d58.Config(), Config58mm())
	}

	d80 := New80mm()
	if d80.Config() != Config80mm() {
		t.Errorf("New80mm().Config() = %+v, want %+v", d80.Config(), Config80mm())
	}
}

func TestDivider(t *testing.T) {
	d58 := New58mm().Divider('-')
	want58 := bytes.Repeat([]byte{'-'}, 32)
	if got := d58.Bytes(); !bytes.Equal(got, want58) {
		t.Errorf("New58mm().Divider('-') len = %d, want 32", len(got))
	}

	d80 := New80mm().Divider('=')
	want80 := bytes.Repeat([]byte{'='}, 48)
	if got := d80.Bytes(); !bytes.Equal(got, want80) {
		t.Errorf("New80mm().Divider('=') len = %d, want 48", len(got))
	}
}

func TestWrapTextAuto(t *testing.T) {
	// 35 chars total -> wraps on 58mm (32), stays single line on 80mm (48)
	text := "Terima kasih telah berbelanja disini"

	d58 := New58mm().WrapTextAuto(text)
	if !bytes.Contains(d58.Bytes(), []byte{'\n'}) {
		t.Errorf("expected WrapTextAuto on 58mm to wrap, got %q", d58.Bytes())
	}

	d80 := New80mm().WrapTextAuto(text)
	if bytes.Contains(d80.Bytes(), []byte{'\n'}) {
		t.Errorf("expected WrapTextAuto on 80mm not to wrap, got %q", d80.Bytes())
	}
}
