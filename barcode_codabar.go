package escpos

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
