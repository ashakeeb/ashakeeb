package main

import (
	"os"
	"github.com/01-edu/z01"
)

func NoDuplicates(s string) []rune {
	seen := make(map[rune]bool)
	res:=[]rune{}

	for _, ch := range s {
		if !seen[ch] {
			seen[ch] = true
			res = append(res, ch)
		}
	}
	return res
}

func main() {
	if len(os.Args) != 3 {
		return
	}

	s1 := os.Args[1]
	s2 := os.Args[2]

	r1 := NoDuplicates(s1) // remove duplicates char
	r2 := NoDuplicates(s2)

	for _, r := range r1 {
		for _, c := range r2 {
			if r == c {
				z01.PrintRune(r)
				
			
			}
		}
	}

	z01.PrintRune('\n')
}