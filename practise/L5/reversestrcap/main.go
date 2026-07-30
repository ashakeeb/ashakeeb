package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	for arg := 1; arg < len(os.Args); arg++ {
		s := os.Args[arg]

		res := ""

		for i := 0; i < len(s); i++ {
			c := s[i]

			if c >= '0' && c <= '9' {
				res += string(c)
			} else if i == len(s)-1 || s[i+1] == ' ' {
				if c >= 'a' && c <= 'z' {
					c = c - 32
				}
				res += string(c)
			} else {
				if c >= 'A' && c <= 'Z' {
					c = c + 32
				}
				res += string(c)
			}

		}
		for _, r := range res {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')

	}
}
