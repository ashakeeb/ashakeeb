package piscine

import "github.com/01-edu/z01"

func IsNegative(num int) {
	if num >= 0 {
		z01.PrintRune(rune(70))
	} else {
		z01.PrintRune(rune(84))
	}
	z01.PrintRune('\n')
}
