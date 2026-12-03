package escpos

// CutType represents the paper cutting mode.
type CutType byte

const (
	CutFull CutType = iota
	CutPartial
)

// Cut cuts the paper using the specified cutting mode.
func (d *Document) Cut(cutType CutType) *Document {
	var value byte

	switch cutType {
	case CutFull:
		value = 0
	case CutPartial:
		value = 1
	default:
		return d
	}

	d.addCommand([]byte{
		0x1D,
		0x56,
		value,
	})

	return d
}

// FeedAndCut advances the paper before cutting it.
func (d *Document) FeedAndCut(lines byte, cutType CutType) *Document {
	if lines > 0 {
		d.Feed(lines)
	}

	return d.Cut(cutType)
}
