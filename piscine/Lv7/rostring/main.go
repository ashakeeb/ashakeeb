package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// check argument
	if len(os.Args) < 2 {
		z01.PrintRune('\n')
		return
	}

	s := os.Args[1]
	words := []string{}

	// extract words manually
	i := 0
	for i < len(s) {
		// skip spaces
		for i < len(s) && s[i] == ' ' {
			i++
		}

		start := i

		// read word
		for i < len(s) && s[i] != ' ' { //"Let there be light"
			i++
		}

		if start < i {
			words = append(words, s[start:i])
		}

	}

	//  rotate left (first word to end)
	if len(words) > 0 {
		first := words[0]            // let
		words = words[1:]            // there to light
		words = append(words, first) // there to light let
	}

	// print result
	for i, w := range words {
		for _, r := range w {
			z01.PrintRune(r)
		}
		if i != len(words)-1 { // new i no add space at the end
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
