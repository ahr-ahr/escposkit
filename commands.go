package escpos

// Initialize appends the ESC/POS printer initialization command.
func (d *Document) Initialize() *Document {
	d.addCommand([]byte{
		0x1B,
		0x40,
	})

	return d
}
