package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		return
	}

	data := []byte(os.Args[1])

	for i := 0; i < len(data); i++ {

		// detect escaped \n
		if data[i] == '\\' && i+1 < len(data) && data[i+1] == 'n' {
			fmt.Println()
			i++ // skip 'n'
			continue
		}

		fmt.Print(" ")
		for j := 0; j < 4; j++ {
			fmt.Print(string(data[i]))
		}
		fmt.Println()
		fmt.Print(string(data[i])) // left edge

		for j := 0; j < 4; j++ {
			fmt.Print(" ")
		}

		fmt.Print(string(data[i])) // right edge
		fmt.Println()

		fmt.Print(" ")
		for j := 0; j < 4; j++ {
			fmt.Print(string(data[i]))
		}
	}
	fmt.Println()
}
