package main

import (
	"os"

	"github.com/01-edu/z01"
)

func Isspace(c byte) bool {
	return c == ' ' || c == '\t'
}

func main() {
	if len(os.Args) != 2 {
		return
	}

	s := os.Args[1]
	firstword := true

	i := 0

	for i < len(s) && Isspace(s[i]) {
		i++
	}

	for i < len(s) {
		if !firstword {
			z01.PrintRune(' ')
			z01.PrintRune(' ')
			z01.PrintRune(' ')

		}

		for i < len(s) && !Isspace(s[i]) {
			z01.PrintRune(rune(s[i]))
			i++
		}
		firstword = false

		for i < len(s) && Isspace(s[i]) {
			i++
		}

	}
	z01.PrintRune('\n')
}
