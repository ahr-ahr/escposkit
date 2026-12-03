package escpos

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
