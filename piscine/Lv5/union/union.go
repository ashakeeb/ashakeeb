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

	
	seen := make(map[rune]bool) // store key = a and value = true for no duplicate
		
	for _, ch := range s1 {
	if !seen[ch] { 
		seen[ch] = true // skip  n if same like n = n
		z01.PrintRune(ch)
		
		}	
	}

	for _, ch := range s2 {
	if !seen[ch] {
		seen[ch] = true
		z01.PrintRune(ch)
		}

	}
	
	z01.PrintRune('\n')
}