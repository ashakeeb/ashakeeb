package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	w := "I have an odd number of arguments"
	s := "I have an even number of arguments"
	sll := []rune(s)
	slk := []rune(w)
	args := os.Args
	counter := len(args[1:])
	if counter%2 == 0 {
		for i := 0; i < len(sll); i++ {
			z01.PrintRune(sll[i])
		}
		z01.PrintRune('\n')

	} else {
		for i := 0; i < len(slk); i++ {
			z01.PrintRune(slk[i])
		}
		z01.PrintRune('\n')
	}
}
