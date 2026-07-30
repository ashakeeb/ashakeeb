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

	i := 0

	firstword := true

	for i < len(s) && Isspace(s[i]) {
		i++
	}

	for i < len(s) {

		if !firstword {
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

func Isspace(c byte) bool {
	return c == ' ' || c == '\t'
}
