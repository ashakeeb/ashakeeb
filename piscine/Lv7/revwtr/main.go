package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) == 0 {
		return
	}

	s := os.Args[1]

	res := []string{}

	i := 0

	for i < len(s) { // scan entir string

		// 1. Skip spaces
		for i < len(s) && s[i] == ' ' {
			i++
		}
		// 2. remember where the  word start: i == 3 for example
		start := i
		for i < len(s) && s[i] != ' ' {
			i++
		}
		// 3. Read until next space and Add words and space beteen beginning of words
		if start < i { // if word exists
			res = append(res, s[start:i])
		}

	}
	// 4. Flipping words
	for i := 0; i < len(res)/2; i++ {
		j := len(res) - 1 - i
		res[i], res[j] = res[j], res[i]

	}
	// 5. converting slice to rune use 2 for-range loops
	for i, w := range res { // use new i so not adding extra space at the end
		for _, r := range w {
			z01.PrintRune(r)
		}
		if i != len(res)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
