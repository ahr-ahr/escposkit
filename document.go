package escpos

// Document represents an ESC/POS document containing
// a sequence of printer commands.
type Document struct {
	commands [][]byte
	config   Config
	codePage CodePage
}

// New creates a new document with default configuration.
func New() *Document {
	doc, _ := NewWithConfig(DefaultConfig())
	return doc
}

// NewWithConfig creates a new document with custom configuration.
func NewWithConfig(config Config) (*Document, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Document{
		commands: make([][]byte, 0),
		config:   config,
	}, nil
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
