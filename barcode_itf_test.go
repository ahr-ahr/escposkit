package escpos

import (
	"strings"
	"testing"
)

func TestValidateITF(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid even digits",
			input: "123456",
			want:  true,
		},
		{
			name:  "two digits",
			input: "12",
			want:  true,
		},
		{
			name:  "all zeros",
			input: "000000",
			want:  true,
		},
		{
			name:  "empty input",
			input: "",
			want:  false,
		},
		{
			name:  "odd number of digits",
			input: "12345",
			want:  false,
		},
		{
			name:  "contains letters",
			input: "1234AB",
			want:  false,
		},
		{
			name:  "contains spaces",
			input: "123 456",
			want:  false,
		},
		{
			name:  "contains special characters",
			input: "12-456",
			want:  false,
		},
		{
			name:  "maximum length",
			input: strings.Repeat("12", 127),
			want:  true,
		},
		{
			name:  "exceeds maximum length",
			input: strings.Repeat("12", 128),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidITF(tt.input)

			if got != tt.want {
				t.Errorf(
					"isValidITF(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}
