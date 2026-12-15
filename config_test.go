package escpos

import "testing"

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.PaperWidth != 58 {
		t.Errorf("expected PaperWidth 58, got %d", config.PaperWidth)
	}

	if config.CharacterWidth != 32 {
		t.Errorf("expected CharacterWidth 32, got %d", config.CharacterWidth)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				PaperWidth:     58,
				CharacterWidth: 32,
			},
		},
		{
			name: "invalid paper width",
			config: Config{
				PaperWidth:     0,
				CharacterWidth: 32,
			},
			wantErr: true,
		},
		{
			name: "invalid character width",
			config: Config{
				PaperWidth:     58,
				CharacterWidth: 0,
			},
			wantErr: true,
		},
		{
			name: "both invalid",
			config: Config{
				PaperWidth:     0,
				CharacterWidth: 0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewWithConfig(t *testing.T) {
	config := Config{
		PaperWidth:     80,
		CharacterWidth: 48,
	}

	doc, err := NewWithConfig(config)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if doc.config.PaperWidth != 80 {
		t.Errorf(
			"expected PaperWidth 80, got %d",
			doc.config.PaperWidth,
		)
	}

	if doc.config.CharacterWidth != 48 {
		t.Errorf(
			"expected CharacterWidth 48, got %d",
			doc.config.CharacterWidth,
		)
	}

	if len(doc.commands) != 0 {
		t.Errorf(
			"expected empty commands, got %d",
			len(doc.commands),
		)
	}
}

func TestDocumentConfig(t *testing.T) {
	config := Config{
		PaperWidth:     80,
		CharacterWidth: 48,
	}

	doc, err := NewWithConfig(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := doc.Config()

	if result.PaperWidth != 80 {
		t.Errorf(
			"expected PaperWidth 80, got %d",
			result.PaperWidth,
		)
	}

	if result.CharacterWidth != 48 {
		t.Errorf(
			"expected CharacterWidth 48, got %d",
			result.CharacterWidth,
		)
	}
}

func TestDocumentConfigReturnsCopy(t *testing.T) {
	doc := New()

	config := doc.Config()
	config.PaperWidth = 80

	if doc.Config().PaperWidth != 58 {
		t.Errorf(
			"expected internal PaperWidth 58, got %d",
			doc.Config().PaperWidth,
		)
	}
}

func TestNewWithConfigInvalid(t *testing.T) {
	config := Config{
		PaperWidth:     0,
		CharacterWidth: 32,
	}

	doc, err := NewWithConfig(config)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if doc != nil {
		t.Fatal("expected nil document for invalid config")
	}
}

func TestConfigPresets(t *testing.T) {
	c58 := Config58mm()
	if c58.PaperWidth != 58 || c58.CharacterWidth != 32 {
		t.Errorf("Config58mm() = %+v, want {PaperWidth:58 CharacterWidth:32}", c58)
	}

	c80 := Config80mm()
	if c80.PaperWidth != 80 || c80.CharacterWidth != 48 {
		t.Errorf("Config80mm() = %+v, want {PaperWidth:80 CharacterWidth:48}", c80)
	}
}
