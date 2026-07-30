package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	for arg := 1; arg < len(os.Args); arg++ { // outter loop

		s := os.Args[arg]

		res := ""

		for i := 0; i < len(s); i++ { //  inner loop

			ch := s[i] // assign s[i] gloabally  to used in if blocks

			if ch >= '0' && ch <= '9' {
				res += string(ch)
			} else if i == len(s)-1 || s[i+1] == ' ' {

				if ch >= 'a' && ch <= 'z' {
					ch = ch - 32
				}
				res += string(ch)

			} else {
				if ch >= 'A' && ch <= 'Z' {
					ch = ch + 32
				}
				res += string(ch)
			}
		} // for loop i

		for _, d := range res { // build the new string in the outter loop
			z01.PrintRune(d)
		}
		z01.PrintRune('\n') // to print nothing if no output

	} // for loop arg
}
