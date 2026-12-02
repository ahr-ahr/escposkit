package escpos

// Document represents an ESC/POS document containing
// a sequence of printer commands.
type Document struct {
	commands [][]byte
}

// New creates a new empty ESC/POS document.
func New() *Document {
	return &Document{
		commands: make([][]byte, 0),
	}
}

// addCommand appends a command to the document.
func (d *Document) addCommand(command []byte) {
	if len(command) == 0 {
		return
	}

	copied := make([]byte, len(command))
	copy(copied, command)

	d.commands = append(d.commands, copied)
}
