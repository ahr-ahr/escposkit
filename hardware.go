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

// DrawerPin represents the cash drawer kick-out connector pin.
type DrawerPin byte

const (
	DrawerPin2 DrawerPin = 0
	DrawerPin5 DrawerPin = 1
)

// OpenDrawer sends the standard ESC p command to kick open the cash drawer
// using pin 2 with default pulse timings (50ms ON, 500ms OFF).
func (d *Document) OpenDrawer() *Document {
	return d.OpenDrawerWithPulse(DrawerPin2, 25, 250)
}

// OpenDrawerWithPulse sends the ESC p command with a custom pin and pulse timings.
// onTime and offTime are in units of 2 milliseconds.
func (d *Document) OpenDrawerWithPulse(pin DrawerPin, onTime, offTime byte) *Document {
	if pin != DrawerPin2 && pin != DrawerPin5 {
		pin = DrawerPin2
	}

	d.addCommand([]byte{
		0x1B,
		0x70,
		byte(pin),
		onTime,
		offTime,
	})

	return d
}

// Beep sounds the printer's internal buzzer using ESC B n t.
// count is the number of beeps (1-9) and duration is the beep length
// in units of 100ms (1-9). Invalid values are ignored.
func (d *Document) Beep(count, duration byte) *Document {
	if count < 1 || count > 9 || duration < 1 || duration > 9 {
		return d
	}

	d.addCommand([]byte{
		0x1B,
		0x42,
		count,
		duration,
	})

	return d
}