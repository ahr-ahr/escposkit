package escpos

// calculateUPCACheckDigit calculates the UPC-A check digit.
func calculateUPCACheckDigit(value string) byte {
	if len(value) != 11 {
		return 0
	}

	sum := 0

	for i := 0; i < 11; i++ {
		digit := int(value[i] - '0')

		if i%2 == 0 {
			sum += digit * 3
		} else {
			sum += digit
		}
	}

	return byte((10 - sum%10) % 10)
}

// validateUPCA validates a 12-digit UPC-A barcode.
func validateUPCA(value string) bool {
	if len(value) != 12 {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	checkDigit := calculateUPCACheckDigit(value[:11])

	return value[11]-'0' == checkDigit
}
