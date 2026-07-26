package main

import (
	"os"
	
	"github.com/01-edu/z01"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		z01.PrintRune('0')
		z01.PrintRune('\n')
		return
	}

	num, err := strconv.Atoi(os.Args[1]) // changing from string to integer
		if err != nil || num <= 1 {
		z01.PrintRune('0')
		z01.PrintRune('\n')
		return
	}

	sum := 0
	for j := num; j >= 2; j-- {
		if Isprime(j) {
			sum= sum + j
		}
	}
	str := strconv.Itoa(sum)

	for _, r := range str {
		z01.PrintRune(r)
	}

	z01.PrintRune('\n')
}

func Isprime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i < n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}




