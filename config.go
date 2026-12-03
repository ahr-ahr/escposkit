package escpos

import "fmt"

// Config represents printer configuration.
type Config struct {
	// PaperWidth represents paper width in millimeters.
	PaperWidth int

	// CharacterWidth represents the maximum characters per line.
	CharacterWidth int
}

// DefaultConfig returns the default printer configuration.
//
// Defaults to 58mm paper with 32 characters per line.
func DefaultConfig() Config {
	return Config{
		PaperWidth:     58,
		CharacterWidth: 32,
	}
}

// Config returns the document's printer configuration.
func (d *Document) Config() Config {
	return d.config
}

// Validate checks whether the printer configuration is valid.
func (c Config) Validate() error {
	if c.PaperWidth <= 0 {
		return fmt.Errorf("paper width must be greater than zero")
	}

	if c.CharacterWidth <= 0 {
		return fmt.Errorf("character width must be greater than zero")
	}

	return nil
}
