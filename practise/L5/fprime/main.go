package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	num, err := strconv.Atoi(os.Args[1])

	if num <= 1 || err != nil {
		return
	}

	n := num
	first := true

	for i := 2; i <= n; i++ {
		for num%i == 0 {
			if !first {
				fmt.Print("*")
			}

			fmt.Print(i)
			first = false
			num /= i
		}
	}
	fmt.Println()
}
