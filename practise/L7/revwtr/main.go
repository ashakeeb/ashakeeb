package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 2 {
		return
	}
	s := os.Args[1]
	words := []string{}

	i := 0
	for i < len(s) {
		for i < len(s) && s[i] == ' ' { // i=0
			i++
		}
		start := i // new i after removing spaces i.e i =3

		for i < len(s) && s[i] != ' ' {
			i++
		}
		if start < i {
			words = append(words, s[start:i])
		}
	}

	for i := 0; i < len(words)/2; i++ { // in swap loop only upto half of len(words)
		j := len(words) - 1 - i

		words[i], words[j] = words[j], words[i]

	}
	for i, w := range words {
		for _, r := range w {
			z01.PrintRune(r)
		}
		if i != len(words)-1 {
			z01.PrintRune(' ')
		}

	}
	z01.PrintRune('\n')
}
