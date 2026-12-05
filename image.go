package escpos

import "image"

// RasterMode represents the scaling mode for GS v 0 raster bit images.
type RasterMode byte

const (
	RasterNormal       RasterMode = 0
	RasterDoubleWidth  RasterMode = 1
	RasterDoubleHeight RasterMode = 2
	RasterQuadruple    RasterMode = 3
)

// RasterImage prints an image.Image using the standard GS v 0 raster bit image command
// in normal scale mode.
func (d *Document) RasterImage(img image.Image) *Document {
	return d.RasterImageWithMode(img, RasterNormal)
}

// RasterImageWithMode prints an image.Image using the GS v 0 command with a custom scaling mode.
// Dark opaque pixels are printed (bit 1); light or transparent pixels are left blank (bit 0).
func (d *Document) RasterImageWithMode(img image.Image, mode RasterMode) *Document {
	if img == nil {
		return d
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return d
	}

	if mode > RasterQuadruple {
		mode = RasterNormal
	}

	widthBytes := (w + 7) / 8
	xL := byte(widthBytes & 0xFF)
	xH := byte((widthBytes >> 8) & 0xFF)
	yL := byte(h & 0xFF)
	yH := byte((h >> 8) & 0xFF)

	cmd := make([]byte, 8+widthBytes*h)
	cmd[0] = 0x1D
	cmd[1] = 0x76
	cmd[2] = 0x30
	cmd[3] = byte(mode)
	cmd[4] = xL
	cmd[5] = xH
	cmd[6] = yL
	cmd[7] = yH

	const offset = 8
	minX, minY := bounds.Min.X, bounds.Min.Y

	switch src := img.(type) {
	case *image.RGBA:
		for y := 0; y < h; y++ {
			rowOffset := offset + y*widthBytes
			rowPix := src.Pix[src.PixOffset(minX, minY+y):]
			for x := 0; x < w; x++ {
				i := x * 4
				if rowPix[i+3] < 0x80 {
					continue
				}
				lum := (299*uint32(rowPix[i]) + 587*uint32(rowPix[i+1]) + 114*uint32(rowPix[i+2])) * 0x101 / 1000
				if lum < 0x8000 {
					cmd[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
				}
			}
		}

	case *image.NRGBA:
		for y := 0; y < h; y++ {
			rowOffset := offset + y*widthBytes
			for x := 0; x < w; x++ {
				r, g, b, a := src.NRGBAAt(minX+x, minY+y).RGBA()
				if a < 0x8000 {
					continue
				}
				lum := (299*r + 587*g + 114*b) / 1000
				if lum < 0x8000 {
					cmd[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
				}
			}
		}

	case *image.Gray:
		for y := 0; y < h; y++ {
			rowOffset := offset + y*widthBytes
			rowPix := src.Pix[src.PixOffset(minX, minY+y):]
			for x := 0; x < w; x++ {
				if rowPix[x] < 0x80 {
					cmd[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
				}
			}
		}

	default:
		for y := 0; y < h; y++ {
			rowOffset := offset + y*widthBytes
			for x := 0; x < w; x++ {
				r, g, b, a := img.At(minX+x, minY+y).RGBA()
				if a < 0x8000 {
					continue
				}
				lum := (299*r + 587*g + 114*b) / 1000
				if lum < 0x8000 {
					cmd[rowOffset+(x>>3)] |= 1 << uint(7-(x&7))
				}
			}
		}
	}

	d.addCommand(cmd)
	return d
}