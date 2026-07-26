package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}

	digits := make([]int, n)
	printComb(digits, 0, 0, n)
	z01.PrintRune('\n')
}

func printComb(digits []int, pos, start, n int) {
	if pos == n {
		for _, d := range digits {
			z01.PrintRune(rune(d + '0'))
		}

		if digits[0] != 10-n {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}

	for i := start; i <= 9-(n-pos)+1; i++ {
		digits[pos] = i
		printComb(digits, pos+1, i+1, n)
	}
}

