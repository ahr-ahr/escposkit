package escpos

import (
	"image"
	"image/color"
	"math/bits"
	"testing"
)

func countPrintedBits(cmd []byte) int {
	// Skip 8-byte GS v 0 header
	if len(cmd) <= 8 {
		return 0
	}
	total := 0
	for _, b := range cmd[8:] {
		total += bits.OnesCount8(b)
	}
	return total
}

func makeGrayImage(w, h int, yVal uint8) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetGray(x, y, color.Gray{Y: yVal})
		}
	}
	return img
}

func TestRasterImageWithOptions_EdgeCases(t *testing.T) {
	doc := New()
	doc.RasterImageWithOptions(nil, RasterOptions{Dither: DitherFloydSteinberg})
	if len(doc.Bytes()) != 0 {
		t.Fatalf("expected empty output for nil image, got %d bytes", len(doc.Bytes()))
	}

	empty := image.NewGray(image.Rect(0, 0, 0, 0))
	doc.RasterImageWithOptions(empty, RasterOptions{Dither: DitherAtkinson})
	if len(doc.Bytes()) != 0 {
		t.Fatalf("expected empty output for empty image, got %d bytes", len(doc.Bytes()))
	}
}

func TestRasterImageWithOptions_DitherGrayMidtone(t *testing.T) {
	// 50% gray (Y=128) on 16x16 = 256 pixels
	img := makeGrayImage(16, 16, 128)

	// Threshold 128: Y=128 is NOT < 128, so 0 printed bits (all white)
	docThresh := New().RasterImageWithOptions(img, RasterOptions{
		Dither:    DitherThreshold,
		Threshold: 128,
	})
	if got := countPrintedBits(docThresh.Bytes()); got != 0 {
		t.Errorf("DitherThreshold(128) on gray(128): expected 0 bits, got %d", got)
	}

	// Floyd-Steinberg: ~50% of 256 pixels should be printed (around 100..156 bits)
	docFS := New().RasterImageWithOptions(img, RasterOptions{
		Dither: DitherFloydSteinberg,
	})
	fsBits := countPrintedBits(docFS.Bytes())
	if fsBits < 90 || fsBits > 165 {
		t.Errorf("DitherFloydSteinberg on gray(128): expected ~128 bits, got %d", fsBits)
	}

	// Atkinson: ~50% of 256 pixels should be printed
	docAtk := New().RasterImageWithOptions(img, RasterOptions{
		Dither: DitherAtkinson,
	})
	atkBits := countPrintedBits(docAtk.Bytes())
	if atkBits < 90 || atkBits > 165 {
		t.Errorf("DitherAtkinson on gray(128): expected ~128 bits, got %d", atkBits)
	}
}

func TestRasterImageWithOptions_CustomThreshold(t *testing.T) {
	img := makeGrayImage(8, 8, 150) // 64 pixels, luminance 150

	// Threshold 200 -> 150 < 200 -> all 64 pixels printed
	doc := New().RasterImageWithOptions(img, RasterOptions{
		Dither:    DitherThreshold,
		Threshold: 200,
	})
	if got := countPrintedBits(doc.Bytes()); got != 64 {
		t.Errorf("expected 64 printed bits with threshold 200, got %d", got)
	}
}

func TestRasterImageWithOptions_TransparentPixels(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8)) // All RGBA(0,0,0,0) transparent
	for _, mode := range []DitherMode{DitherThreshold, DitherFloydSteinberg, DitherAtkinson} {
		doc := New().RasterImageWithOptions(img, RasterOptions{Dither: mode})
		if got := countPrintedBits(doc.Bytes()); got != 0 {
			t.Errorf("mode %d: expected 0 bits for transparent image, got %d", mode, got)
		}
	}
}

func BenchmarkRasterImage_FloydSteinberg_384x128(b *testing.B) {
	img := makeGrayImage(384, 128, 128)
	opts := RasterOptions{Dither: DitherFloydSteinberg}
	
	for b.Loop() {
		_ = New().RasterImageWithOptions(img, opts).Bytes()
	}
}

func BenchmarkRasterImage_Atkinson_384x128(b *testing.B) {
	img := makeGrayImage(384, 128, 128)
	opts := RasterOptions{Dither: DitherAtkinson}
	
	for b.Loop() {
		_ = New().RasterImageWithOptions(img, opts).Bytes()
	}
}