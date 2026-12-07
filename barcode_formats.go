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

// isValidITF validates Interleaved 2 of 5 barcode data.
func isValidITF(value string) bool {
	if len(value) == 0 || len(value) > 255 || len(value)%2 != 0 {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	return true
}

// isValidCODABAR validates CODABAR barcode data.
func isValidCODABAR(value string) bool {
	if len(value) < 2 || len(value) > 255 {
		return false
	}

	// Validate start character.
	if !isCODABARGuard(value[0]) {
		return false
	}

	// Validate stop character.
	if !isCODABARGuard(value[len(value)-1]) {
		return false
	}

	// Validate data characters.
	for i := 1; i < len(value)-1; i++ {
		if !isCODABARDataCharacter(value[i]) {
			return false
		}
	}

	return true
}

// isCODABARGuard checks whether a character is a valid
// CODABAR start or stop character.
func isCODABARGuard(char byte) bool {
	return char == 'A' ||
		char == 'B' ||
		char == 'C' ||
		char == 'D'
}

// isCODABARDataCharacter checks whether a character is
// supported as CODABAR data.
func isCODABARDataCharacter(char byte) bool {
	return (char >= '0' && char <= '9') ||
		char == '-' ||
		char == '$' ||
		char == ':' ||
		char == '/' ||
		char == '.' ||
		char == '+'
}