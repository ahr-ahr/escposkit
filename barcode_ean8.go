package escpos

// calculateEAN8CheckDigit calculates the EAN-8 check digit.
func calculateEAN8CheckDigit(value string) byte {
	if len(value) != 7 {
		return 0
	}

	sum := 0

	for i := 0; i < 7; i++ {
		digit := int(value[i] - '0')

		if i%2 == 0 {
			sum += digit * 3
		} else {
			sum += digit
		}
	}

	return byte((10 - sum%10) % 10)
}

// validateEAN8 validates an 8-digit EAN-8 barcode.
func validateEAN8(value string) bool {
	if len(value) != 8 {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	checkDigit := calculateEAN8CheckDigit(value[:7])

	return value[7]-'0' == checkDigit
}
