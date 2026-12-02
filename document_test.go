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
