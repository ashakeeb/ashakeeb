package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 2 {
		z01.PrintRune('\n')
		return
	}

	s := os.Args[1]
	word := []string{}

	i := 0
	for i < len(s) { // loop on this slice (let)
		for i < len(s) && s[i] == ' ' {
			i++
		}
		start := i

		for i < len(s) && s[i] != ' ' {
			i++
		}
		if start < i {
			word = append(word, s[start:i])
		}
	}
	if len(word) > 0 { // stop panic make sure []string not empty
		first := word[0] // split word into 2 part
		word = word[1:]
		word = append(word, first)
	}

	for i, w := range word {
		for _, r := range w {
			z01.PrintRune(r)
		}
		if i != len(word)-1 {
			z01.PrintRune(' ')
		}

	}
	z01.PrintRune('\n')
}
