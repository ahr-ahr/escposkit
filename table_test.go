package escpos

import (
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

func BenchmarkTable_ReceiptItems(b *testing.B) {
	cols := []Column{
		{Width: 16, Align: AlignLeft},
		{Width: 4, Align: AlignCenter},
		{Width: 12, Align: AlignRight},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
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