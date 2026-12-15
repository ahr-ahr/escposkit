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

// New58mm creates a new document configured for 58mm paper (32 chars/line).
func New58mm() *Document {
	doc, _ := NewWithConfig(Config58mm())
	return doc
}

// New80mm creates a new document configured for 80mm paper (48 chars/line).
func New80mm() *Document {
	doc, _ := NewWithConfig(Config80mm())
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

// Reset clears all buffered commands and resets the active code page
// to the default (CodePageUTF8) while preserving the document configuration.
// The underlying command slice capacity is retained for reuse.
func (d *Document) Reset() *Document {
	d.commands = d.commands[:0]
	d.codePage = CodePageUTF8
	return d
}

// Raw appends raw ESC/POS command bytes directly to the document.
// Empty slices are ignored.
func (d *Document) Raw(data []byte) *Document {
	d.addCommand(data)
	return d
}