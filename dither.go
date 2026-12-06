package escpos

import "image"

// DitherMode determines the algorithm used to convert grayscale images to 1-bit monochrome.
type DitherMode uint8

const (
	// DitherThreshold uses simple thresholding (default, fastest).
	DitherThreshold DitherMode = iota
	// DitherFloydSteinberg distributes quantization error to 4 neighbors (smooth gradients).
	DitherFloydSteinberg
	// DitherAtkinson distributes 75% of quantization error to 6 neighbors (high contrast, great for thermal printers).
	DitherAtkinson
)

// RasterOptions configures how an image is converted to a GS v 0 raster command.
type RasterOptions struct {
	Mode      RasterMode
	Dither    DitherMode
	Threshold uint8 // Defaults to 128 if 0
}

// RasterImageWithOptions prints an image.Image using the GS v 0 command with custom options
// such as scaling mode, dithering algorithm, and luminance threshold.
func (d *Document) RasterImageWithOptions(img image.Image, opts RasterOptions) *Document {
	if img == nil {
		return d
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return d
	}

	mode := opts.Mode
	if mode > RasterQuadruple {
		mode = RasterNormal
	}

	threshold := opts.Threshold
	if threshold == 0 {
		threshold = 128
	}

	// Fast-path: default threshold with standard 128 uses existing zero-overhead implementation
	if opts.Dither == DitherThreshold && threshold == 128 {
		return d.RasterImageWithMode(img, mode)
	}

	widthBytes := (w + 7) / 8
	cmd := make([]byte, 8+widthBytes*h)
	cmd[0] = 0x1D
	cmd[1] = 0x76
	cmd[2] = 0x30
	cmd[3] = byte(mode)
	cmd[4] = byte(widthBytes & 0xFF)
	cmd[5] = byte((widthBytes >> 8) & 0xFF)
	cmd[6] = byte(h & 0xFF)
	cmd[7] = byte((h >> 8) & 0xFF)

	switch opts.Dither {
	case DitherFloydSteinberg:
		ditherFloydSteinberg(img, bounds, w, h, widthBytes, int16(threshold), cmd[8:])
	case DitherAtkinson:
		ditherAtkinson(img, bounds, w, h, widthBytes, int16(threshold), cmd[8:])
	default:
		ditherThreshold(img, bounds, w, h, widthBytes, int16(threshold), cmd[8:])
	}

	d.addCommand(cmd)
	return d
}

// addRowLuminance adds 8-bit luminance (0..255) for row y into dst.
// Transparent pixels (alpha < 128) are treated as white (255).
func addRowLuminance(img image.Image, minX, y, w int, dst []int16) {
	switch src := img.(type) {
	case *image.RGBA:
		rowPix := src.Pix[src.PixOffset(minX, y):]
		for x := 0; x < w; x++ {
			i := x * 4
			if rowPix[i+3] < 0x80 {
				dst[x] += 255
				continue
			}
			lum := (299*uint32(rowPix[i]) + 587*uint32(rowPix[i+1]) + 114*uint32(rowPix[i+2])) / 1000
			dst[x] += int16(lum)
		}
	case *image.NRGBA:
		for x := 0; x < w; x++ {
			r, g, b, a := src.NRGBAAt(minX+x, y).RGBA()
			if a < 0x8000 {
				dst[x] += 255
				continue
			}
			lum := (299*r + 587*g + 114*b) / 1000 >> 8
			dst[x] += int16(lum)
		}
	case *image.Gray:
		rowPix := src.Pix[src.PixOffset(minX, y):]
		for x := 0; x < w; x++ {
			dst[x] += int16(rowPix[x])
		}
	default:
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(minX+x, y).RGBA()
			if a < 0x8000 {
				dst[x] += 255
				continue
			}
			lum := (299*r + 587*g + 114*b) / 1000 >> 8
			dst[x] += int16(lum)
		}
	}
}

func ditherThreshold(img image.Image, bounds image.Rectangle, w, h, widthBytes int, threshold int16, out []byte) {
	row := make([]int16, w)
	minX, minY := bounds.Min.X, bounds.Min.Y

	for y := 0; y < h; y++ {
		for i := range row {
			row[i] = 0
		}
		addRowLuminance(img, minX, minY+y, w, row)

		rowOffset := y * widthBytes
		for x := 0; x < w; x++ {
			if row[x] < threshold {
				out[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
			}
		}
	}
}

func ditherFloydSteinberg(img image.Image, bounds image.Rectangle, w, h, widthBytes int, threshold int16, out []byte) {
	// Single allocation for 2 rolling rows
	buf := make([]int16, w*2)
	curRow := buf[:w]
	nextRow := buf[w:]
	minX, minY := bounds.Min.X, bounds.Min.Y

	for y := 0; y < h; y++ {
		addRowLuminance(img, minX, minY+y, w, curRow)
		rowOffset := y * widthBytes

		for x := 0; x < w; x++ {
			oldVal := curRow[x]
			var newVal int16
			if oldVal < threshold {
				out[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
				newVal = 0
			} else {
				newVal = 255
			}

			err := oldVal - newVal
			if x+1 < w {
				curRow[x+1] += (err * 7) / 16
			}
			if y+1 < h {
				if x > 0 {
					nextRow[x-1] += (err * 3) / 16
				}
				nextRow[x] += (err * 5) / 16
				if x+1 < w {
					nextRow[x+1] += err / 16
				}
			}
		}

		// Rotate rows and clear the new nextRow
		curRow, nextRow = nextRow, curRow
		for i := range nextRow {
			nextRow[i] = 0
		}
	}
}

func ditherAtkinson(img image.Image, bounds image.Rectangle, w, h, widthBytes int, threshold int16, out []byte) {
	// Single allocation for 3 rolling rows
	buf := make([]int16, w*3)
	curRow := buf[:w]
	next1 := buf[w : w*2]
	next2 := buf[w*2:]
	minX, minY := bounds.Min.X, bounds.Min.Y

	for y := 0; y < h; y++ {
		addRowLuminance(img, minX, minY+y, w, curRow)
		rowOffset := y * widthBytes

		for x := 0; x < w; x++ {
			oldVal := curRow[x]
			var newVal int16
			if oldVal < threshold {
				out[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
				newVal = 0
			} else {
				newVal = 255
			}

			e := (oldVal - newVal) / 8
			if x+1 < w {
				curRow[x+1] += e
			}
			if x+2 < w {
				curRow[x+2] += e
			}
			if y+1 < h {
				if x > 0 {
					next1[x-1] += e
				}
				next1[x] += e
				if x+1 < w {
					next1[x+1] += e
				}
			}
			if y+2 < h {
				next2[x] += e
			}
		}

		// Rotate rows and clear the new next2
		curRow, next1, next2 = next1, next2, curRow
		for i := range next2 {
			next2[i] = 0
		}
	}
}