package escpos

import "testing"

func TestCalculateEAN13CheckDigit(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected byte
	}{
		{
			name:     "standard EAN13 example",
			value:    "400638133393",
			expected: 1,
		},
		{
			name:     "all zeros",
			value:    "000000000000",
			expected: 0,
		},
		{
			name:     "another valid example",
			value:    "590123412345",
			expected: 7,
		},
		{
			name:     "invalid length",
			value:    "12345",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateEAN13CheckDigit(tt.value)

			if result != tt.expected {
				t.Errorf("expected check digit %d, got %d",
					tt.expected, result)
			}
		})
	}
}

func TestValidateEAN13(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{
			name:  "valid EAN13",
			value: "4006381333931",
			valid: true,
		},
		{
			name:  "valid all zeros",
			value: "0000000000000",
			valid: true,
		},
		{
			name:  "invalid check digit",
			value: "4006381333932",
			valid: false,
		},
		{
			name:  "too short",
			value: "400638133393",
			valid: false,
		},
		{
			name:  "too long",
			value: "40063813339312",
			valid: false,
		},
		{
			name:  "contains letters",
			value: "40063813339A1",
			valid: false,
		},
		{
			name:  "contains spaces",
			value: "40063813339 1",
			valid: false,
		},
		{
			name:  "empty value",
			value: "",
			valid: false,
		},
		{
			name:  "contains unicode digits",
			value: "40063813339１",
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateEAN13(tt.value)

			if result != tt.valid {
				t.Errorf("expected valid=%t, got %t",
					tt.valid, result)
			}
		})
	}
}
