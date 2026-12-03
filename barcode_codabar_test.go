package escpos

import (
	"strings"
	"testing"
)

func TestValidateCODABAR(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid numeric data",
			input: "A12345B",
			want:  true,
		},
		{
			name:  "valid special characters",
			input: "C123-$:/.+D",
			want:  true,
		},
		{
			name:  "valid zero data",
			input: "A0B",
			want:  true,
		},
		{
			name:  "minimum length",
			input: "AB",
			want:  true,
		},
		{
			name:  "invalid start character",
			input: "E12345B",
			want:  false,
		},
		{
			name:  "invalid stop character",
			input: "A12345E",
			want:  false,
		},
		{
			name:  "missing start character",
			input: "12345B",
			want:  false,
		},
		{
			name:  "missing stop character",
			input: "A12345",
			want:  false,
		},
		{
			name:  "contains lowercase",
			input: "A123bB",
			want:  false,
		},
		{
			name:  "contains unsupported character",
			input: "A123@B",
			want:  false,
		},
		{
			name:  "empty input",
			input: "",
			want:  false,
		},
		{
			name:  "maximum length",
			input: "A" + strings.Repeat("1", 253) + "B",
			want:  true,
		},
		{
			name:  "exceeds maximum length",
			input: "A" + strings.Repeat("1", 254) + "B",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidCODABAR(tt.input)

			if got != tt.want {
				t.Errorf(
					"isValidCODABAR(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}
