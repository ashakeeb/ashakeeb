package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	r1 := Noduplicate(s1)
	r2 := Noduplicate(s2)

	for _, c1 := range r1 {
		for _, c2 := range r2 {
			if c1 == c2 {
				z01.PrintRune(c1)
			}
		}
	}
	z01.PrintRune('\n')
}

func Noduplicate(s string) []rune {
	res := []rune{}

	seen := make(map[rune]bool)
	for _, ch := range s {
		if !seen[ch] {
			res = append(res, ch)
			seen[ch] = true
		}
	}
	return res
}
