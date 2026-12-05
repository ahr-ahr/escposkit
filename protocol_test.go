package escpos

import (
	"fmt"
	"strings"
	"testing"
)

// parsedCommand merepresentasikan satu unit command ESC/POS hasil parsing stream.
type parsedCommand struct {
	name string
	raw  []byte
}

// parseESCPOSStream memvalidasi raw byte stream berdasarkan aturan protokol ESC/POS.
func parseESCPOSStream(stream []byte) ([]parsedCommand, error) {
	var cmds []parsedCommand
	i := 0

	for i < len(stream) {
		b := stream[i]

		switch b {
		case 0x0A: // LF
			cmds = append(cmds, parsedCommand{"LF", stream[i : i+1]})
			i++

		case 0x1B: // ESC
			if i+1 >= len(stream) {
				return nil, fmt.Errorf("truncated ESC at offset %d", i)
			}
			cmd := stream[i+1]
			switch cmd {
			case 0x40, 0x32: // ESC @ (Init), ESC 2 (Default Line Spacing)
				cmds = append(cmds, parsedCommand{fmt.Sprintf("ESC 0x%02X", cmd), stream[i : i+2]})
				i += 2
			case 0x20, 0x2D, 0x33, 0x45, 0x61, 0x64: // ESC SP, -, 3, E, a, d (1-byte param)
				if i+2 >= len(stream) {
					return nil, fmt.Errorf("truncated ESC 0x%02X param at offset %d", cmd, i)
				}
				cmds = append(cmds, parsedCommand{fmt.Sprintf("ESC 0x%02X", cmd), stream[i : i+3]})
				i += 3
			default:
				return nil, fmt.Errorf("unknown ESC command 0x%02X at offset %d", cmd, i)
			}

		case 0x1D: // GS
			if i+1 >= len(stream) {
				return nil, fmt.Errorf("truncated GS at offset %d", i)
			}
			cmd := stream[i+1]
			switch cmd {
			case 0x21, 0x42, 0x48, 0x56, 0x68, 0x77: // GS !, B, H, V, h, w (1-byte param)
				if i+2 >= len(stream) {
					return nil, fmt.Errorf("truncated GS 0x%02X param at offset %d", cmd, i)
				}
				cmds = append(cmds, parsedCommand{fmt.Sprintf("GS 0x%02X", cmd), stream[i : i+3]})
				i += 3

			case 0x6B: // GS k (Barcode Function B: 1D 6B m n d1...dn)
				if i+3 >= len(stream) {
					return nil, fmt.Errorf("truncated GS k header at offset %d", i)
				}
				m := stream[i+2]
				n := int(stream[i+3])
				if m < 65 || m > 73 {
					return nil, fmt.Errorf("unsupported barcode type m=%d at offset %d", m, i)
				}
				end := i + 4 + n
				if end > len(stream) {
					return nil, fmt.Errorf("truncated GS k payload: need %d bytes, got %d", n, len(stream)-(i+4))
				}
				cmds = append(cmds, parsedCommand{fmt.Sprintf("GS k (m=%d, n=%d)", m, n), stream[i:end]})
				i = end

			case 0x28: // GS ( k (QR Code: 1D 28 6B pL pH cn fn ...)
				if i+4 >= len(stream) {
					return nil, fmt.Errorf("truncated GS ( header at offset %d", i)
				}
				if stream[i+2] != 0x6B {
					return nil, fmt.Errorf("unexpected GS ( subcommand 0x%02X at offset %d", stream[i+2], i)
				}
				pL := int(stream[i+3])
				pH := int(stream[i+4])
				payloadLen := pL + (pH << 8)
				end := i + 5 + payloadLen
				if end > len(stream) {
					return nil, fmt.Errorf("truncated GS ( k payload: need %d bytes, got %d", payloadLen, len(stream)-(i+5))
				}
				if payloadLen < 2 {
					return nil, fmt.Errorf("invalid GS ( k payload length %d at offset %d", payloadLen, i)
				}
				fn := stream[i+6]
				cmds = append(cmds, parsedCommand{fmt.Sprintf("GS ( k (fn=0x%02X, len=%d)", fn, payloadLen), stream[i:end]})
				i = end

			default:
				return nil, fmt.Errorf("unknown GS command 0x%02X at offset %d", cmd, i)
			}

		default: // Plain text
			start := i
			for i < len(stream) && stream[i] != 0x0A && stream[i] != 0x1B && stream[i] != 0x1D {
				i++
			}
			cmds = append(cmds, parsedCommand{"TEXT", stream[start:i]})
		}
	}

	return cmds, nil
}

// 1. Uji alur struk lengkap dari Initialize sampai Cut.
func TestProtocolFullReceiptStream(t *testing.T) {
	doc := New().
		Initialize().
		Align(AlignCenter).
		Bold(true).
		FontSize(2, 2).
		Text("TOKO ESCPOS").
		NewLine().
		NormalSize().
		Bold(false).
		Separator('=', 32).
		NewLine().
		Align(AlignLeft).
		Columns(32, "QTY", "ITEM", "PRICE").
		NewLine().
		KeyValue("Total", "Rp25.000", 32).
		NewLine().
		WrapText("Terima kasih telah berbelanja di toko kami", 32).
		NewLine().
		Align(AlignCenter).
		BarcodeHeight(80).
		BarcodeWidth(3).
		BarcodeHRI(BarcodeHRIBottom).
		Code128("INV-2026-001").
		NewLine().
		QRCode("https://github.com/ahr-ahr/escposkit").
		FeedAndCut(3, CutPartial)

	cmds, err := parseESCPOSStream(doc.Bytes())
	if err != nil {
		t.Fatalf("protocol validation failed: %v", err)
	}

	if len(cmds) == 0 {
		t.Fatal("expected parsed commands, got 0")
	}

	if cmds[0].name != "ESC 0x40" {
		t.Errorf("expected first command to be ESC @ (0x40), got %s", cmds[0].name)
	}

	if cmds[len(cmds)-1].name != "GS 0x56" {
		t.Errorf("expected last command to be GS V (0x56), got %s", cmds[len(cmds)-1].name)
	}
}

// 2. Uji ketujuh jenis barcode dalam satu stream untuk memastikan panjang data (n) akurat.
func TestProtocolAllBarcodesStream(t *testing.T) {
	doc := New().
		Initialize().
		BarcodeHeight(60).
		BarcodeWidth(2).
		BarcodeHRI(BarcodeHRIBottom).
		UPCA("03600029145").
		NewLine().
		EAN13("400638133393").
		NewLine().
		EAN8("9638507").
		NewLine().
		Code39("HELLO-123").
		NewLine().
		ITF("123456").
		NewLine().
		CODABAR("A12345B").
		NewLine().
		Code128("A{B-123").
		FeedAndCut(2, CutFull)

	cmds, err := parseESCPOSStream(doc.Bytes())
	if err != nil {
		t.Fatalf("all-barcodes protocol validation failed: %v", err)
	}

	expectedBarcodes := []string{
		"GS k (m=65, n=12)", // UPC-A
		"GS k (m=67, n=13)", // EAN-13
		"GS k (m=68, n=8)",  // EAN-8
		"GS k (m=69, n=9)",  // CODE39
		"GS k (m=70, n=6)",  // ITF
		"GS k (m=71, n=7)",  // CODABAR
		"GS k (m=73, n=10)", // CODE128 ("{B" + "A{{B-123")
	}

	var foundBarcodes []string
	for _, cmd := range cmds {
		if strings.HasPrefix(cmd.name, "GS k ") {
			foundBarcodes = append(foundBarcodes, cmd.name)
		}
	}

	if len(foundBarcodes) != len(expectedBarcodes) {
		t.Fatalf("expected %d barcodes, got %d: %v", len(expectedBarcodes), len(foundBarcodes), foundBarcodes)
	}

	for i, want := range expectedBarcodes {
		if foundBarcodes[i] != want {
			t.Errorf("barcode[%d] = %q, want %q", i, foundBarcodes[i], want)
		}
	}
}

// 3. Uji urutan 5 langkah QR Code dan encoding panjang data little-endian (pL/pH).
func TestProtocolQRCodeSequenceAndLength(t *testing.T) {
	tests := []struct {
		name           string
		payload        string
		wantStoreLen   int
		wantErrorLevel QRErrorCorrection
	}{
		{
			name:           "short payload",
			payload:        "HELLO",
			wantStoreLen:   5 + 3,
			wantErrorLevel: QRErrorCorrectionM,
		},
		{
			name:           "long payload exceeding 255 bytes",
			payload:        strings.Repeat("A", 300),
			wantStoreLen:   300 + 3,
			wantErrorLevel: QRErrorCorrectionH,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := New().QRCodeWithOptions(tt.payload, 6, tt.wantErrorLevel)

			cmds, err := parseESCPOSStream(doc.Bytes())
			if err != nil {
				t.Fatalf("QR protocol validation failed: %v", err)
			}

			expectedSeq := []string{
				"GS ( k (fn=0x41, len=4)",
				"GS ( k (fn=0x43, len=3)",
				"GS ( k (fn=0x45, len=3)",
				fmt.Sprintf("GS ( k (fn=0x50, len=%d)", tt.wantStoreLen),
				"GS ( k (fn=0x51, len=3)",
			}

			if len(cmds) != len(expectedSeq) {
				t.Fatalf("expected %d QR commands, got %d", len(expectedSeq), len(cmds))
			}

			for i, want := range expectedSeq {
				if cmds[i].name != want {
					t.Errorf("QR step[%d] = %q, want %q", i, cmds[i].name, want)
				}
			}
		})
	}
}

// 4. Uji kombinasi padat style, spacing, dan alignment agar tidak saling bertabrakan.
func TestProtocolStateAndCollision(t *testing.T) {
	doc := New().
		Initialize().
		LineSpacing(40).
		CharacterSpacing(4).
		Align(AlignRight).
		Bold(true).
		Underline(true).
		Invert(true).
		FontSize(2, 1).
		Text("PROMO").
		NewLine().
		NormalSize().
		Invert(false).
		Underline(false).
		Bold(false).
		Align(AlignLeft).
		CharacterSpacing(0).
		DefaultLineSpacing().
		Text("Normal text").
		NewLine().
		Cut(CutFull)

	cmds, err := parseESCPOSStream(doc.Bytes())
	if err != nil {
		t.Fatalf("state & collision protocol validation failed: %v", err)
	}

	// Pastikan tidak ada command yang hilang atau tergabung salah.
	const expectedCommandCount = 20
	if len(cmds) != expectedCommandCount {
		t.Errorf("expected %d parsed commands, got %d", expectedCommandCount, len(cmds))
	}
}