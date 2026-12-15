# ESCPosKit

A lightweight, zero-dependency ESC/POS command generation library written in Go.

## Overview

ESCPosKit builds receipt documents using a fluent API and encodes them into raw ESC/POS byte sequences for compatible thermal receipt printers (58mm / 80mm).

It is strictly a **command generator**—not a printer driver or POS application—so the resulting `[]byte` payload can be sent over any transport layer (TCP/LAN, USB, Serial, or Bluetooth) via `Bytes()` or `io.WriterTo`.

## Features

- **Zero External Dependencies:** Built purely with the Go standard library.
- **Paper Presets & Helpers:** Ready-to-use `New58mm()` (32 chars) and `New80mm()` (48 chars) constructors with config-aware `Divider()` and `WrapTextAuto()`, plus `TextLn()` and `Raw([]byte)` escape hatch.
- **Text & Styling:** Bold, underline, double-strike (`ESC G`), inverted text, 90° rotation (`ESC V`), upside-down (`ESC {`), built-in fonts (`ESC M` Font A/B), font sizing (`GS !`), and alignment (`left`, `center`, `right`).
- **Character Encoding & Code Pages:** Emit `ESC t n` and automatically encode non-ASCII characters (PC437, Windows-1252, PC858) with rune-accurate layout alignment and safe `?` fallback.
- **Layout & Tables:** Structured multi-column tables with alignment and word wrapping, key-value rows, columns, separators, and line spacing (`ESC 2`, `ESC 3`).
- **Paper & Hardware Control:** Paper feed, partial/full cut (`GS V`), printer initialization (`ESC @`), buzzer/beep (`ESC B`), and cash drawer kick-out pulses (`ESC p`).
- **1D Barcodes:** Code128, Code39, EAN-13, EAN-8, UPC-A, ITF, and CODABAR with configurable height, width, and HRI position.
- **2D QR Codes:** Native ESC/POS QR code generation (`GS ( k`).
- **Raster Images & Dithering:** Print any Go `image.Image` using `GS v 0` with threshold, Floyd-Steinberg, or Atkinson dithering.
- **Streaming & Buffer Reuse:** Implements `io.WriterTo` (`WriteTo`) for zero-copy streaming and `Reset()` to reuse document buffers across receipts.

## Installation

```bash
go get github.com/ahr-ahr/escposkit

```

## Quick Start

```go
package main

import (
	"log"
	"net"

	escpos "[github.com/ahr-ahr/escposkit](https://github.com/ahr-ahr/escposkit)"
)

func main() {
	doc := escpos.New58mm().
		Initialize().
		CodePage(escpos.CodePageWPC1252).
		Align(escpos.AlignCenter).
		Bold(true).
		FontSize(2, 2).
		TextLn("KOPI NUSANTARA").
		NormalSize().
		Bold(false).
		TextLn("Jl. Tunjungan No. 45, Surabaya").
		Divider('=').NewLine().
		Align(escpos.AlignLeft).
		KeyValue("Es Kopi Susu ×2", "44.000", 32).NewLine().
		KeyValue("Croissant ×1", "18.000", 32).NewLine().
		Divider('-').NewLine().
		Bold(true).
		FontSize(1, 2).
		KeyValue("TOTAL", "Rp62.000", 32).NewLine().
		NormalSize().
		Bold(false).
		Divider('=').NewLine().
		Align(escpos.AlignCenter).
		WrapTextAuto("Terima kasih atas kunjungan Anda!").NewLine().
		NewLine().
		BarcodeHeight(55).
		BarcodeWidth(2).
		BarcodeHRI(escpos.BarcodeHRIBottom).
		Code128("INV202612150042").NewLine().
		NewLine().
		QRCode("[https://github.com/ahr-ahr/escposkit](https://github.com/ahr-ahr/escposkit)").NewLine().
		FeedAndCut(3, escpos.CutPartial).
		Beep(1, 2).
		OpenDrawer()

	// Send raw ESC/POS bytes to a network thermal printer (port 9100)
	conn, err := net.Dial("tcp", "192.168.1.100:9100")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if _, err := doc.WriteTo(conn); err != nil {
		log.Fatal(err)
	}
}

```

See [`examples/visual_test/main.go`](./examples/visual_test/main.go) for a complete receipt example including a dithered raster logo and multi-column table.

## Character Encoding & Code Pages (`ESC t n`)

Most thermal printers default to single-byte character tables rather than UTF-8. Sending raw UTF-8 symbols (such as `×`, `€`, `£`, `±`) can result in garbled text (_mojibake_).

Use `CodePage()` to emit the `ESC t n` command and automatically encode subsequent text (including `Text()`, `TextLn()`, `KeyValue()`, `Columns()`, `WrapText()`, and `Table`):

```go
doc := escpos.New58mm().
	Initialize().
	CodePage(escpos.CodePageWPC1252).
	TextLn("Air Mineral 600ml ×3\n").
	TextLn("Total: €12.50\n").
	FeedAndCut(3, escpos.CutPartial)

```

### Supported Code Pages

| Constant          | ESC/POS Command               | Description                             |
| ----------------- | ----------------------------- | --------------------------------------- |
| `CodePageUTF8`    | _(none)_                      | Raw UTF-8 passthrough (default)         |
| `CodePagePC437`   | `ESC t 0` (`0x1B 0x74 0x00`)  | PC437 (USA: Standard Europe)            |
| `CodePageWPC1252` | `ESC t 16` (`0x1B 0x74 0x10`) | Windows-1252 (Latin-1 + `€`, `×`, etc.) |
| `CodePagePC858`   | `ESC t 19` (`0x1B 0x74 0x13`) | PC858 (Euro)                            |

Unmapped characters safely fall back to `?`.

## Visual Preview

Rendered via `CrossEscPosEmulator` over TCP:
![Receipt Preview](./assets/receipt-preview.png)

## Verification & Testing

Run the test suite:

```bash
go test -cover ./...

```

The library is verified across three layers:

1. **Unit & Fuzz Tests:** Exact byte-level verification and native Go fuzzing for styling, tables, code pages, barcodes, QR codes, raster images, and cash drawer commands.
2. **Protocol Stream Tests:** End-to-end validation of generated ESC/POS byte streams.
3. **Emulator Visual Tests:** Full receipt rendering verified against `CrossEscPosEmulator` over TCP.

> **Note:** Physical thermal printer hardware testing has not yet been performed.

## License

MIT License
