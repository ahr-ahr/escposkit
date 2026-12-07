package escpos

import (
	"strings"
	"testing"
)

func TestTable_BasicAndWrap(t *testing.T) {
	doc := New()
	doc.NewTable(
		Column{Width: 10, Align: AlignLeft},
		Column{Width: 4, Align: AlignCenter},
		Column{Width: 8, Align: AlignRight},
	).
		Row("Item", "Qty", "Subtotal").
		Separator('-').
		Row("Es Kopi Susu", "2x", "44.000").
		Done()

	got := string(doc.Bytes())
	want := "" +
		"Item      Qty Subtotal\n" +
		"----------------------\n" +
		"Es Kopi    2x   44.000\n" +
		"Susu                  \n"

	if got != want {
		t.Errorf("Table output mismatch.\nGot:\n%q\nWant:\n%q", got, want)
	}
}

func TestTable_HardBreakLongWord(t *testing.T) {
	doc := New()
	doc.NewTable(
		Column{Width: 5, Align: AlignLeft},
	).Row("ABCDEFGH")

	got := string(doc.Bytes())
	want := "ABCDE\nFGH  \n"
	if got != want {
		t.Errorf("Hard break mismatch.\nGot:  %q\nWant: %q", got, want)
	}
}

func TestTable_UTF8Safe(t *testing.T) {
	doc := New()
	doc.NewTable(
		Column{Width: 6, Align: AlignLeft},
		Column{Width: 6, Align: AlignRight},
	).Row("Kopi×2", "€10.00")

	got := string(doc.Bytes())
	want := "Kopi×2€10.00\n"
	if got != want {
		t.Errorf("UTF-8 mismatch.\nGot:  %q\nWant: %q", got, want)
	}
}

func TestTable_EmptyColumns(t *testing.T) {
	doc := New()
	doc.NewTable().Row("ignored").Separator('-')
	if len(doc.Bytes()) != 0 {
		t.Errorf("expected empty output for table with no columns, got %q", string(doc.Bytes()))
	}
}

func TestTable_EdgeCases(t *testing.T) {
	// 1. Separator(0) fallback ke '-', cell kosong, baris kosong (\n\n), & hard-break setelah kata pendek
	doc := New()
	doc.NewTable(
		Column{Width: 5, Align: AlignLeft},
		Column{Width: 0, Align: AlignLeft}, // diabaikan
	).
		Separator(0).
		Row("").
		Row("A\n\nB").
		Row("Hi ABCDEFGH")

	got := string(doc.Bytes())
	want := "" +
		"-----\n" +
		"     \n" +
		"A    \n" +
		"     \n" +
		"B    \n" +
		"Hi   \n" +
		"ABCDE\n" +
		"FGH  \n"

	if got != want {
		t.Fatalf("Edge cases mismatch.\nGot:\n%q\nWant:\n%q", got, want)
	}

	// 2. Direct test wrapText dengan width <= 0
	if lines := wrapText("test", 0); lines != nil {
		t.Fatalf("expected nil for width <= 0, got %v", lines)
	}

	// 3. Direct test writeAligned saat teks melebihi width (truncation)
	var sb strings.Builder
	writeAligned(&sb, "ABCDEF", 3, AlignLeft)
	if sb.String() != "ABC" {
		t.Fatalf("expected truncated 'ABC', got %q", sb.String())
	}
}

func BenchmarkTable_ReceiptItems(b *testing.B) {
	cols := []Column{
		{Width: 16, Align: AlignLeft},
		{Width: 4, Align: AlignCenter},
		{Width: 12, Align: AlignRight},
	}
	
	for b.Loop() {
		doc := New()
		doc.NewTable(cols...).
			Row("Item", "Qty", "Subtotal").
			Separator('-').
			Row("Es Kopi Susu Gula Aren", "2x", "44.000").
			Row("Croissant Almond", "1x", "28.000").
			Row("Air Mineral 600ml", "3x", "15.000")
		_ = doc.Bytes()
	}
}