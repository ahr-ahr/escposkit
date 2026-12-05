package escpos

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