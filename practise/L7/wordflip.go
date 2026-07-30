package piscine

import (
	"strings"
)

func WordFlip(str string) string {
	if len(str) == 0 {
		return "Invalid Output\n"
	}
	// 1. Trim spaces

	str = strings.TrimSpace(str)
	if str == "" {
		return "\n"
	}
	// 2. Split and clean

	parts := strings.Split(str, " ")
	words := []string{}

	for _, w := range parts {
		if w != "" {
			words = append(words, w)
		}
	}

	// 3. Flipping words

	for i := 0; i < len(words)/2; i++ { // upto half i.e i=0 and i=1
		j := len(words) - 1 - i

		words[i], words[j] = words[j], words[i]

	}
	// 4 print the words
	res := ""

	for i, w := range words {
		res += w
		if i != len(words)-1 {
			res += " "
		}
	}

	return res + "\n"
}
