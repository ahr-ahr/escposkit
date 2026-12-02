package escpos

// Bytes encodes the document into a raw ESC/POS byte sequence.
func (d *Document) Bytes() []byte {
	var result []byte

	for _, command := range d.commands {
		result = append(result, command...)
	}

	return result
}
