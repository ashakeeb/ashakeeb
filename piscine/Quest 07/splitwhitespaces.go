package piscine

func SplitWhiteSpaces(s string) []string {
	var words []string
	word := ""

	for _, ch := range s {
		if ch == ' ' || ch == '\t' || ch == '\n' {
			if word != "" {
				words = append(words, word) // save the word
				word = ""                   // reset for next word
			}
		} else {
			word += string(ch) // build the current word
		}
	}

	// Add the last word if the string doesn't end with a separator
	if word != "" {
		words = append(words, word)
	}

	return words
}

