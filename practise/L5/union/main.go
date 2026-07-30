package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 3 {
		z01.PrintRune('\n')
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	seen1 := make(map[rune]bool)

	for _, ch := range s1 {
		if !seen1[ch] {
			z01.PrintRune(ch)
			seen1[ch] = true
		}
	}

	for _, ch := range s2 {
		if !seen1[ch] {
			z01.PrintRune(ch)
			seen1[ch] = true
		}
	}
	z01.PrintRune('\n')
}
