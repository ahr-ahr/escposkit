package escpos

import "testing"

func TestCalculateEAN8CheckDigit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  byte
	}{
		{
			name:  "valid EAN-8 example",
			input: "9638507",
			want:  4,
		},
		{
			name:  "all zeros",
			input: "0000000",
			want:  0,
		},
		{
			name:  "another EAN-8 example",
			input: "1234567",
			want:  0,
		},
		{
			name:  "invalid length",
			input: "123456",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateEAN8CheckDigit(tt.input)

			if got != tt.want {
				t.Errorf(
					"calculateEAN8CheckDigit(%q) = %d, want %d",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestValidateEAN8(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid EAN-8",
			input: "96385074",
			want:  true,
		},
		{
			name:  "all zeros",
			input: "00000000",
			want:  true,
		},
		{
			name:  "invalid check digit",
			input: "96385075",
			want:  false,
		},
		{
			name:  "too short",
			input: "9638507",
			want:  false,
		},
		{
			name:  "too long",
			input: "963850741",
			want:  false,
		},
		{
			name:  "contains letters",
			input: "9638507A",
			want:  false,
		},
		{
			name:  "contains spaces",
			input: "9638 074",
			want:  false,
		},

		{
			name:  "empty value",
			input: "",
			want:  false,
		},

		{
			name:  "contains unicode digits",
			input: "963850７",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateEAN8(tt.input)

			if got != tt.want {
				t.Errorf(
					"validateEAN8(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}
