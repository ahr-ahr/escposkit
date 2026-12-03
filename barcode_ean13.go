package escpos

// calculateEAN13CheckDigit calculates the EAN-13 check digit.
func calculateEAN13CheckDigit(value string) byte {
	if len(value) != 12 {
		return 0
	}

	sum := 0

	for i := 0; i < 12; i++ {
		digit := int(value[i] - '0')

		if i%2 == 0 {
			sum += digit
		} else {
			sum += digit * 3
		}
	}

	return byte((10 - sum%10) % 10)
}

// validateEAN13 validates a 13-digit EAN-13 barcode.
func validateEAN13(value string) bool {
	if len(value) != 13 {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	checkDigit := calculateEAN13CheckDigit(value[:12])

	return value[12]-'0' == checkDigit
}
