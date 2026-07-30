package main

import (
	"fmt"
	"os"
)

// Check if a character is a vowel
func isVowel(c rune) bool {
	switch c {
	case 'a', 'e', 'i', 'o', 'u',
		'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}

func main() {
	// If no arguments → print nothing
	if len(os.Args) < 2 {
		return
	}

	// Step 1: join all arguments with space
	text := ""
	for i := 1; i < len(os.Args); i++ {
		if i > 1 {
			text += " "
		}
		text += os.Args[i]
	}

	// Step 2: convert to rune slice
	runes := []rune(text)

	// Step 3: collect vowels
	var vowels []rune
	for _, ch := range runes {
		if isVowel(ch) {
			vowels = append(vowels, ch)
		}
	}

	// Step 4: reverse vowels in place
	j := len(vowels) - 1
	for i := 0; i < len(runes); i++ {
		if isVowel(runes[i]) {
			runes[i] = vowels[j]
			j--
		}
	}

	// Step 5: print result
	fmt.Println(string(runes))
}
