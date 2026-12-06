package escpos

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestRasterImage_NilAndEmpty(t *testing.T) {
	if got := New().RasterImage(nil).Bytes(); len(got) != 0 {
		t.Fatalf("expected empty bytes for nil image, got % X", got)
	}

	empty := image.NewRGBA(image.Rect(0, 0, 0, 0))
	if got := New().RasterImage(empty).Bytes(); len(got) != 0 {
		t.Fatalf("expected empty bytes for empty image, got % X", got)
	}
}

func TestRasterImage_ExactBytes(t *testing.T) {
	// 8x2 image:
	// Row 0: alternating black, white, black, white... -> 10101010 (0xAA)
	// Row 1: all black -> 11111111 (0xFF)
	img := image.NewRGBA(image.Rect(0, 0, 8, 2))
	for x := 0; x < 8; x++ {
		if x%2 == 0 {
			img.Set(x, 0, color.Black)
		} else {
			img.Set(x, 0, color.White)
		}
		img.Set(x, 1, color.Black)
	}

	got := New().RasterImage(img).Bytes()
	want := []byte{
		0x1D, 0x76, 0x30, 0x00, // GS v 0, mode normal
		0x01, 0x00, // xL=1, xH=0 (1 byte wide)
		0x02, 0x00, // yL=2, yH=0 (2 dots high)
		0xAA, // row 0
		0xFF, // row 1
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("RasterImage() = % X, want % X", got, want)
	}
}

func TestRasterImage_NonMultipleOf8Width(t *testing.T) {
	// 5x1 all black -> 11111000 (0xF8)
	img := image.NewRGBA(image.Rect(0, 0, 5, 1))
	for x := 0; x < 5; x++ {
		img.Set(x, 0, color.Black)
	}

	got := New().RasterImage(img).Bytes()
	want := []byte{
		0x1D, 0x76, 0x30, 0x00,
		0x01, 0x00,
		0x01, 0x00,
		0xF8,
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("got % X, want % X", got, want)
	}
}

func TestRasterImageWithMode_AndTransparency(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 1))
	// Pixel 0 is transparent (should not print), Pixel 1 is black -> 01000000 (0x40)
	img.Set(0, 0, color.RGBA{0, 0, 0, 0})
	img.Set(1, 0, color.Black)

	got := New().RasterImageWithMode(img, RasterQuadruple).Bytes()
	want := []byte{
		0x1D, 0x76, 0x30, 0x03,
		0x01, 0x00,
		0x01, 0x00,
		0x40,
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X, want % X", got, want)
	}

	// Invalid mode falls back to RasterNormal (0x00)
	gotFallback := New().RasterImageWithMode(img, RasterMode(99)).Bytes()
	if gotFallback[3] != byte(RasterNormal) {
		t.Fatalf("expected fallback mode 0x00, got 0x%02X", gotFallback[3])
	}
}

func TestRasterImage_ImageTypes(t *testing.T) {
	// Target 8x1 pattern: pixel 0 transparent/white, pixel 1 & 3 black -> 01010000 (0x50)
	want := []byte{
		0x1D, 0x76, 0x30, 0x00,
		0x01, 0x00,
		0x01, 0x00,
		0x50,
	}

	// 1. *image.NRGBA
	nrgba := image.NewNRGBA(image.Rect(0, 0, 8, 1))
	for x := 0; x < 8; x++ {
		nrgba.SetNRGBA(x, 0, color.NRGBA{255, 255, 255, 255})
	}
	nrgba.SetNRGBA(0, 0, color.NRGBA{0, 0, 0, 0})   // transparent
	nrgba.SetNRGBA(1, 0, color.NRGBA{0, 0, 0, 255}) // black
	nrgba.SetNRGBA(3, 0, color.NRGBA{0, 0, 0, 255}) // black

	// 2. *image.Gray
	gray := image.NewGray(image.Rect(0, 0, 8, 1))
	for x := 0; x < 8; x++ {
		gray.SetGray(x, 0, color.Gray{Y: 255})
	}
	gray.SetGray(1, 0, color.Gray{Y: 0})
	gray.SetGray(3, 0, color.Gray{Y: 0})

	// 3. Fallback / default (*image.RGBA64)
	rgba64 := image.NewRGBA64(image.Rect(0, 0, 8, 1))
	for x := 0; x < 8; x++ {
		rgba64.SetRGBA64(x, 0, color.RGBA64{0xFFFF, 0xFFFF, 0xFFFF, 0xFFFF})
	}
	rgba64.SetRGBA64(0, 0, color.RGBA64{0, 0, 0, 0})      // transparent
	rgba64.SetRGBA64(1, 0, color.RGBA64{0, 0, 0, 0xFFFF}) // black
	rgba64.SetRGBA64(3, 0, color.RGBA64{0, 0, 0, 0xFFFF}) // black

	tests := []struct {
		name string
		img  image.Image
	}{
		{"NRGBA", nrgba},
		{"Gray", gray},
		{"RGBA64_Default", rgba64},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := New().RasterImage(tc.img).Bytes()
			if !bytes.Equal(got, want) {
				t.Fatalf("%s: got % X, want % X", tc.name, got, want)
			}
		})
	}
}