package main

import (
	"fmt"
	"image"
	"image/color"
	"net"
	"os"
	"time"

	escpos "github.com/ahr-ahr/escposkit"
)

// makeStoreLogo generates a 64x32 logo with grayscale shading to showcase dithering.
func makeStoreLogo() image.Image {
	const w, h = 64, 32
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Fill subtle vertical grayscale gradient background (light gray to white)
	for y := 0; y < h; y++ {
		shade := uint8(190 + (y*65)/h)
		c := color.RGBA{R: shade, G: shade, B: shade, A: 255}
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}

	// Draw outer border (2px)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < 2 || x >= w-2 || y < 2 || y >= h-2 {
				img.Set(x, y, color.Black)
			}
		}
	}

	// Draw coffee cup with horizontal shading (dark left -> medium gray right)
	for y := 10; y < 24; y++ {
		for x := 20; x < 42; x++ {
			shade := uint8((x - 20) * 140 / 22)
			img.Set(x, y, color.RGBA{R: shade, G: shade, B: shade, A: 255})
		}
	}
	// Cup handle
	for y := 13; y < 21; y++ {
		for x := 42; x < 47; x++ {
			if y == 13 || y == 14 || y == 19 || y == 20 || x >= 45 {
				img.Set(x, y, color.Black)
			}
		}
	}
	// Saucer
	for y := 25; y < 27; y++ {
		for x := 16; x < 46; x++ {
			img.Set(x, y, color.Black)
		}
	}

	return img
}

func main() {
	const width = 32

	doc := escpos.New().
		Initialize().
		// Logo & Header Toko (menggunakan Atkinson Dithering)
		Align(escpos.AlignCenter).
		RasterImageWithOptions(makeStoreLogo(), escpos.RasterOptions{
			Mode:   escpos.RasterNormal,
			Dither: escpos.DitherAtkinson,
		}).
		NewLine().
		Bold(true).
		FontSize(2, 2).
		Text("KOPI NUSANTARA").
		NewLine().
		NormalSize().
		Bold(false).
		Text("Jl. Tunjungan No. 45, Surabaya").
		NewLine().
		Text("Telp: 031-555-0192").
		NewLine().
		Separator('=', width).
		NewLine().
		// Info Transaksi
		Align(escpos.AlignLeft).
		KeyValue("No. Struk", "INV-20261205-0042", width).
		NewLine().
		KeyValue("Tanggal", "06/12/2026 13:24", width).
		NewLine().
		KeyValue("Kasir", "Budi", width).
		NewLine().
		KeyValue("Tipe", "Dine In - Meja 04", width).
		NewLine().
		Separator('-', width).
		NewLine()

	// Daftar Item menggunakan Table Builder (18 + 4 + 10 = 32 chars)
	doc.NewTable(
		escpos.Column{Width: 18, Align: escpos.AlignLeft},
		escpos.Column{Width: 4, Align: escpos.AlignCenter},
		escpos.Column{Width: 10, Align: escpos.AlignRight},
	).
		Row("Item", "Qty", "Subtotal").
		Separator('-').
		Row("Es Kopi Susu Gula Aren (L)", "2x", "44.000").
		Row("Caramel Macchiato (Hot)", "1x", "28.000").
		Row("Croissant Butter", "1x", "18.000").
		Separator('-').
		Done().
		// Ringkasan Pembayaran
		KeyValue("Subtotal", "90.000", width).
		NewLine().
		KeyValue("Diskon Member", "-5.000", width).
		NewLine().
		KeyValue("PB1 (10%)", "8.500", width).
		NewLine().
		Separator('-', width).
		NewLine().
		Bold(true).
		FontSize(1, 2).
		KeyValue("TOTAL", "Rp93.500", width).
		NewLine().
		NormalSize().
		Bold(false).
		KeyValue("Tunai", "Rp100.000", width).
		NewLine().
		KeyValue("Kembali", "Rp6.500", width).
		NewLine().
		Separator('=', width).
		NewLine().
		// Footer
		Align(escpos.AlignCenter).
		WrapText("Terima kasih atas kunjungan Anda! Simpan struk ini sebagai bukti pembayaran yang sah.", width).
		NewLine().
		NewLine().
		// Barcode & QR Code
		BarcodeHeight(55).
		BarcodeWidth(2).
		BarcodeHRI(escpos.BarcodeHRIBottom).
		Code128("INV202612050042").
		NewLine().
		NewLine().
		Text("Scan untuk e-Receipt:").
		NewLine().
		QRCode("https://github.com/ahr-ahr/escposkit").
		NewLine().
		FeedAndCut(3, escpos.CutPartial).
		OpenDrawer()

	raw := doc.Bytes()

	// Simpan juga ke file .bin sebagai backup
	if err := os.WriteFile("receipt.bin", raw, 0644); err != nil {
		fmt.Printf("gagal simpan receipt.bin: %v\n", err)
	}

	// Kirim ke ESC/POS Emulator via TCP port 9110
	addr := "127.0.0.1:9110"
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		fmt.Printf("gagal terhubung ke emulator di %s: %v\n", addr, err)
		fmt.Println("Pastikan ESC/POS Emulator sudah berjalan dan listen di port 9110.")
		return
	}
	defer conn.Close()

	n, err := conn.Write(raw)
	if err != nil {
		fmt.Printf("gagal mengirim data: %v\n", err)
		return
	}

	fmt.Printf("Berhasil mengirim %d bytes ke %s\n", n, addr)
}