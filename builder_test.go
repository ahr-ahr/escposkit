package escpos

import (
	"bytes"
	"testing"
)

func TestTextAndFeed(t *testing.T) {
	if got := New().Text("Hello").Bytes(); !bytes.Equal(got, []byte("Hello")) {
		t.Fatalf("Text() = % X, want % X", got, []byte("Hello"))
	}

	if got := New().NewLine().Bytes(); !bytes.Equal(got, []byte{0x0A}) {
		t.Fatalf("NewLine() = % X, want 0A", got)
	}

	if got := New().Feed(0).Bytes(); len(got) != 0 {
		t.Fatalf("Feed(0) = % X, want empty", got)
	}

	if got := New().Feed(3).Bytes(); !bytes.Equal(got, []byte{0x1B, 0x64, 0x03}) {
		t.Fatalf("Feed(3) = % X, want 1B 64 03", got)
	}
}