package escpos

import "testing"

func TestCalculateUPCACheckDigit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  byte
	}{
		{
			name:  "valid UPC-A example",
			input: "03600029145",
			want:  2,
		},
		{
			name:  "all zeros",
			input: "00000000000",
			want:  0,
		},
		{
			name:  "another UPC-A example",
			input: "12345678901",
			want:  2,
		},
		{
			name:  "invalid length",
			input: "1234567890",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateUPCACheckDigit(tt.input)

			if got != tt.want {
				t.Errorf(
					"calculateUPCACheckDigit(%q) = %d, want %d",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestValidateUPCA(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid UPC-A",
			input: "036000291452",
			want:  true,
		},
		{
			name:  "all zeros",
			input: "000000000000",
			want:  true,
		},
		{
			name:  "invalid check digit",
			input: "036000291453",
			want:  false,
		},
		{
			name:  "too short",
			input: "03600029145",
			want:  false,
		},
		{
			name:  "too long",
			input: "0360002914523",
			want:  false,
		},
		{
			name:  "contains letters",
			input: "03600029145A",
			want:  false,
		},
		{
			name:  "contains spaces",
			input: "03600 291452",
			want:  false,
		},
		{
			name:  "empty value",
			input: "",
			want:  false,
		},
		{
			name:  "contains unicode digits",
			input: "03600029145２",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateUPCA(tt.input)

			if got != tt.want {
				t.Errorf(
					"validateUPCA(%q) = %v, want %v",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}
