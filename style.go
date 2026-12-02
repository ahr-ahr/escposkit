package escpos

// Bold enables or disables bold text.
func (d *Document) Bold(enabled bool) *Document {
    var value byte

    if enabled {
        value = 1
    }

    d.addCommand([]byte{
        0x1B,
        0x45,
        value,
    })

    return d
}


 // Underline enables or disables text underlining.
func (d *Document) Underline(enabled bool) *Document {
    var value byte

    if enabled {
        value = 1
    }

    d.addCommand([]byte{
        0x1B,
        0x2D,
        value,
    })

    return d
}

// Invert enables or disables reverse printing mode.
func (d *Document) Invert(enabled bool) *Document {
	var value byte

	if enabled {
		value = 1
	}

	d.addCommand([]byte{
		0x1D,
		0x42,
		value,
	})

	return d
}