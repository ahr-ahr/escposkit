package escpos

import (
	"image"
	"image/color"
	"testing"
)

func FuzzTableRow(f *testing.F) {
	f.Add("Es Kopi Susu Gula Aren", 10, uint8(0))
	f.Add("", 0, uint8(1))
	f.Add("A\n\nB\tC", 3, uint8(2))
	f.Add("SuperLongWordWithoutSpaces1234567890", 5, uint8(99))
	f.Add("Kopi×2 €10.00 🚀🔥", 4, uint8(1))

	f.Fuzz(func(t *testing.T, text string, width int, align uint8) {
		// Batasi width ekstrem agar tidak OOM saat alokasi buffer
		if width > 200 || width < -10 {
			return
		}
		doc := New()
		doc.NewTable(Column{Width: width, Align: Alignment(align)}).
			Row(text).
			Separator(0).
			Done()
		_ = doc.Bytes()
	})
}

func FuzzRasterImageWithOptions(f *testing.F) {
	f.Add(8, 8, uint8(0), uint8(0), uint8(128), uint8(100))
	f.Add(1, 1, uint8(3), uint8(1), uint8(0), uint8(0))
	f.Add(13, 7, uint8(99), uint8(2), uint8(255), uint8(255))
	f.Add(0, 0, uint8(0), uint8(1), uint8(128), uint8(128))

	f.Fuzz(func(t *testing.T, w, h int, mode, dither, threshold, pix uint8) {
		// Batasi ukuran gambar maksimal 64x64 agar fuzzing tetap ngebut
		if w < 0 || h < 0 || w > 64 || h > 64 {
			return
		}
		img := image.NewGray(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				img.SetGray(x, y, color.Gray{Y: pix})
			}
		}

		doc := New().RasterImageWithOptions(img, RasterOptions{
			Mode:      RasterMode(mode),
			Dither:    DitherMode(dither),
			Threshold: threshold,
		})
		_ = doc.Bytes()
	})
}

func FuzzValidateEAN13(f *testing.F) {
	f.Add("4006381333931")
	f.Add("")
	f.Add("12345")
	f.Add("40063813339A1")

	f.Fuzz(func(t *testing.T, value string) {
		_ = validateEAN13(value)
	})
}