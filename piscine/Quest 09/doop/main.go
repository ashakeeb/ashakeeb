package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	const MaxInt = 9223372036854775807
	const MinInt = -9223372036854775808

	a, err1 := strconv.Atoi(os.Args[1])
	b, err2 := strconv.Atoi(os.Args[3])
	op := os.Args[2]

	if err1 != nil || err2 != nil {
		return
	}

	if op == "+" {
		if (b > 0 && a > MaxInt-b) || (b < 0 && a < MinInt-b) {
			return
		}
		fmt.Println(a + b)
	}

	if op == "-" {
		if (b < 0 && a > MaxInt+b) || (b > 0 && a < MinInt+b) {
			return
		}
		fmt.Println(a - b)
	}

	if op == "*" {
		if a != 0 && b != 0 {
			if (a > 0 && b > 0 && a > MaxInt/b) ||
				(a > 0 && b < 0 && b < MinInt/a) ||
				(a < 0 && b > 0 && a < MinInt/b) ||
				(a < 0 && b < 0 && a < MaxInt/b) {
				return
			}
		}
		fmt.Println(a * b)
	}

	if op == "/" {
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		fmt.Println(a / b)
	}

	if op == "%" {
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		fmt.Println(a % b)
	}
}
