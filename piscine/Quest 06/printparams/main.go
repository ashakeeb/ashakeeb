package main

import (
	"os"

	"github.com/01-edu/z01"
)
func main() {
	args := os.Args[1:] //start from index 1 not 0 which path of the program

	for _, str := range args { // change slices of Args to string
		for _, r := range str { // change the string str to r rune
			z01.PrintRune(r)
			
		}
		z01.PrintRune('\n')
	}
	

}