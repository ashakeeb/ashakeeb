package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// No arguments -> print help
	if len(args) == 0 {
		printHelp()
		return
	}

	flags := 0

	for _, arg := range args {

		// -h has priority
		if arg == "-h" {
			printHelp()
			return
		}

		// Must start with '-'
		if len(arg) < 2 || arg[0] != '-' {
			    printInvalid()
			    return
			}
			
			if arg[1] == 'h' {
			    printHelp()
			    return
			}

		// Read every option after '-'
		for i := 1; i < len(arg); i++ {
			ch := arg[i]

			if ch < 'a' || ch > 'z' {
				printInvalid()
				return
			}

			// Turn on the bit
			flags |= 1 << (ch - 'a')
		}
	}

	// Print 32 bits
	for i := 31; i >= 0; i-- {

		if flags&(1<<i) != 0 {
			z01.PrintRune('1')
		} else {
			z01.PrintRune('0')
		}

		// Space every 8 bits
		if i%8 == 0 && i != 0 {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')
}

func printInvalid() {
	for _, r := range "Invalid Option\n" {
		z01.PrintRune(r)
	}
}

func printHelp() {
	for _, r := range "options: abcdefghijklmnopqrstuvwxyz\n" {
		z01.PrintRune(r)
	}
}