package escpos

import "fmt"

// Config represents printer configuration.
type Config struct {
	// PaperWidth represents paper width in millimeters.
	PaperWidth int

	// CharacterWidth represents the maximum characters per line.
	CharacterWidth int
}

// Config58mm returns the standard configuration for 58mm thermal paper
// (32 characters per line).
func Config58mm() Config {
	return Config{
		PaperWidth:     58,
		CharacterWidth: 32,
	}
}

// Config80mm returns the standard configuration for 80mm thermal paper
// (48 characters per line).
func Config80mm() Config {
	return Config{
		PaperWidth:     80,
		CharacterWidth: 48,
	}
}

// DefaultConfig returns the default printer configuration.
//
// Defaults to 58mm paper with 32 characters per line.
func DefaultConfig() Config {
	return Config58mm()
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
