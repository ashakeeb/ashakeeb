package piscine

import (
	"github.com/01-edu/z01"
	//"github.com/01-edu/z01.PrintRune"
)

func PrintStr(s string) {
	arr := []rune(s) // slicing "hellow word"

	for i := 0; i <= len(s)-1; i++ {
		z01.PrintRune(arr[i])
		

	}
	z01.PrintRune('\n')
}
