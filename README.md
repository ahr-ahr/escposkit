# ESCPosKit

A lightweight, zero-dependency ESC/POS command generation library written in Go.

## Overview

ESCPosKit builds receipt documents using a fluent API and encodes them into raw ESC/POS byte sequences for compatible thermal receipt printers (58mm / 80mm).

It is strictly a **command generator**—not a printer driver or POS application—so the resulting `[]byte` payload can be sent over any transport layer (TCP/LAN, USB, Serial, or Bluetooth).

## Features

- **Zero External Dependencies:** Built purely with the Go standard library.
- **Text & Styling:** Bold, underline, inverted text, font sizing (`GS !`), and alignment (`left`, `center`, `right`).
- **Layout Helpers:** Key-value rows, multi-column formatting, separators, and word wrapping.
- **Paper & Line Control:** Custom/default line spacing (`ESC 2`, `ESC 3`), paper feed, partial/full cut, and printer initialization (`ESC @`).
- **1D Barcodes:** Code128, Code39, EAN-13, EAN-8, UPC-A, ITF, and CODABAR with configurable height, width, and HRI position.
- **2D QR Codes:** Native ESC/POS QR code generation (`GS ( k`).
- **Raster Images:** Print any Go `image.Image` using `GS v 0` raster bit image commands.
- **Cash Drawer:** Trigger cash drawer kick-out pulses (`ESC p`).

## Installation

```bash
go get [github.com/ahr-ahr/escposkit](https://github.com/ahr-ahr/escposkit)
```

## Quick Start

```
package main

import (
	"log"
	"net"

	escpos "[github.com/ahr-ahr/escposkit](https://github.com/ahr-ahr/escposkit)"
)

func main() {
	const width = 32

	doc := escpos.New().
		Initialize().
		Align(escpos.AlignCenter).
		Bold(true).
		FontSize(2, 2).
		Text("KOPI NUSANTARA").NewLine().
		NormalSize().
		Bold(false).
		Text("Jl. Tunjungan No. 45, Surabaya").NewLine().
		Separator('=', width).NewLine().
		Align(escpos.AlignLeft).
		KeyValue("Es Kopi Susu x2", "44.000", width).NewLine().
		KeyValue("Croissant x1", "18.000", width).NewLine().
		Separator('-', width).NewLine().
		Bold(true).
		FontSize(1, 2).
		KeyValue("TOTAL", "Rp62.000", width).NewLine().
		NormalSize().
		Bold(false).
		Separator('=', width).NewLine().
		Align(escpos.AlignCenter).
		BarcodeHeight(55).
		BarcodeWidth(2).
		BarcodeHRI(escpos.BarcodeHRIBottom).
		Code128("INV202612050042").NewLine().
		NewLine().
		QRCode("[https://github.com/ahr-ahr/escposkit](https://github.com/ahr-ahr/escposkit)").NewLine().
		FeedAndCut(3, escpos.CutPartial).
		OpenDrawer()

	// Send raw ESC/POS bytes to a network thermal printer (port 9100)
	conn, err := net.Dial("tcp", "192.168.1.100:9100")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if _, err := conn.Write(doc.Bytes()); err != nil {
		log.Fatal(err)
	}
}

```

See [`examples/visual_test/main.go`](./examples/visual_test/main.go) for a complete receipt example including a raster logo.

## Visual Preview

Rendered via `CrossEscPosEmulator` over TCP:
![Receipt Preview](./assets/receipt-preview.png)

## Verification & Testing

Run the test suite:

```bash
go test -cover ./...

```

The library is verified across three layers:

1. **Unit Tests:** Exact byte-level verification for styling, layout, barcodes, QR codes, raster images, and cash drawer commands.
2. **Protocol Stream Tests:** End-to-end validation of generated ESC/POS byte streams.
3. **Emulator Visual Tests:** Full receipt rendering verified against `CrossEscPosEmulator` over TCP.

> **Note:** Physical thermal printer hardware testing has not yet been performed for `v0.1.0`.

## License

MIT License
