package piscine

func NRune(s string, n int) rune {
	runes := []rune(s)

	// Check if the provided index n is valid for the rune slice.
	if n-1 < 0 || n > len(runes) {
		return 0
	}

	return runes[n-1]
}
