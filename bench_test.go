package escpos

import (
	"image"
	"image/color"
	"testing"
)

func BenchmarkReceiptGeneration(b *testing.B) {
	const width = 32
	b.ReportAllocs()
	

	for b.Loop() {
		doc := New().
			Initialize().
			Align(AlignCenter).
			Bold(true).
			FontSize(2, 2).
			Text("KOPI NUSANTARA").NewLine().
			NormalSize().
			Bold(false).
			Text("Jl. Tunjungan No. 45, Surabaya").NewLine().
			Separator('=', width).NewLine().
			Align(AlignLeft).
			KeyValue("Es Kopi Susu x2", "44.000", width).NewLine().
			KeyValue("Caramel Macchiato x1", "28.000", width).NewLine().
			KeyValue("Croissant Butter x1", "18.000", width).NewLine().
			Separator('-', width).NewLine().
			Bold(true).
			KeyValue("TOTAL", "Rp90.000", width).NewLine().
			Bold(false).
			Align(AlignCenter).
			Code128("INV202612050042").NewLine().
			QRCode("https://github.com/ahr-ahr/escposkit").NewLine().
			FeedAndCut(3, CutPartial).
			OpenDrawer()

		_ = doc.Bytes()
	}
}

func BenchmarkRasterImage_384x128(b *testing.B) {
	// 384px adalah lebar standar penuh kertas termal 58mm
	img := image.NewRGBA(image.Rect(0, 0, 384, 128))
	for y := 0; y < 128; y++ {
		for x := 0; x < 384; x++ {
			if (x+y)%2 == 0 {
				img.Set(x, y, color.Black)
			} else {
				img.Set(x, y, color.White)
			}
		}
	}

	b.ReportAllocs()
	

	for b.Loop() {
		_ = New().RasterImage(img).Bytes()
	}
}