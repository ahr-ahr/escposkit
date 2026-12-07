package escpos

// CodePage represents a printer character code table (ESC t n).
type CodePage uint8

const (
	// CodePageUTF8 sends raw UTF-8 bytes without conversion (default).
	CodePageUTF8 CodePage = iota
	// CodePagePC437 selects PC437 (USA: Standard Europe, ESC t 0).
	CodePagePC437
	// CodePageWPC1252 selects Windows-1252 (ESC t 16).
	CodePageWPC1252
	// CodePagePC858 selects PC858 (Euro, ESC t 19).
	CodePagePC858
)

// CodePage sets the active character code table on the printer (ESC t n)
// and configures text encoding for subsequent text commands.
func (d *Document) CodePage(cp CodePage) *Document {
	switch cp {
	case CodePagePC437:
		d.codePage = cp
		d.addCommand([]byte{0x1B, 0x74, 0x00})
	case CodePageWPC1252:
		d.codePage = cp
		d.addCommand([]byte{0x1B, 0x74, 0x10})
	case CodePagePC858:
		d.codePage = cp
		d.addCommand([]byte{0x1B, 0x74, 0x13})
	case CodePageUTF8:
		d.codePage = cp
	}
	return d
}

// encodeText converts a UTF-8 string into the document's active CodePage bytes.
func (d *Document) encodeText(s string) []byte {
	if d.codePage == CodePageUTF8 {
		return []byte(s)
	}

	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r < 0x80 {
			out = append(out, byte(r))
			continue
		}
		out = append(out, encodeRune(r, d.codePage))
	}
	return out
}

func encodeRune(r rune, cp CodePage) byte {
	switch cp {
	case CodePageWPC1252:
		if r >= 0xA0 && r <= 0xFF {
			return byte(r)
		}
		if b, ok := wpc1252Extra[r]; ok {
			return b
		}
	case CodePagePC858:
		if b, ok := pc858Map[r]; ok {
			return b
		}
	case CodePagePC437:
		if b, ok := pc437Map[r]; ok {
			return b
		}
	}
	return '?'
}

var wpc1252Extra = map[rune]byte{
	'€': 0x80, '‚': 0x82, 'ƒ': 0x83, '„': 0x84, '…': 0x85,
	'†': 0x86, '‡': 0x87, 'ˆ': 0x88, '‰': 0x89, 'Š': 0x8A,
	'‹': 0x8B, 'Œ': 0x8C, 'Ž': 0x8E, '‘': 0x91, '’': 0x92,
	'“': 0x93, '”': 0x94, '•': 0x95, '–': 0x96, '—': 0x97,
	'˜': 0x98, '™': 0x99, 'š': 0x9A, '›': 0x9B, 'œ': 0x9C,
	'ž': 0x9E, 'Ÿ': 0x9F,
}

var pc858Map = map[rune]byte{
	'€': 0xD5, '×': 0x9E, '£': 0x9C, '¥': 0xBE,
	'±': 0xF1, '°': 0xF8, '÷': 0xF6, 'é': 0x82,
	'ü': 0x81, 'ä': 0x84, 'ö': 0x94, 'ç': 0x87,
	'ñ': 0xA4, 'Ñ': 0xA5, '¡': 0xAD, '¿': 0xA8,
}

var pc437Map = map[rune]byte{
	'£': 0x9C, '¥': 0x9D, '±': 0xF1, '°': 0xF8,
	'÷': 0xF6, 'é': 0x82, 'ü': 0x81, 'ä': 0x84,
	'ö': 0x94, 'ç': 0x87, 'ñ': 0xA4, 'Ñ': 0xA5,
	'¡': 0xAD, '¿': 0xA8, '²': 0xFD, '½': 0xAB,
	'¼': 0xAC,
}