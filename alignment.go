package escpos

// Alignment represents text alignment modes.
type Alignment byte

const (
    AlignLeft Alignment = iota
    AlignCenter
    AlignRight
)

// Align sets the text alignment.
func (d *Document) Align(alignment Alignment) *Document {
    if alignment > AlignRight {
        return d
    }

    d.addCommand([]byte{
        0x1B,
        0x61,
        byte(alignment),
    })

    return d
}