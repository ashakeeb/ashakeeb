package main

import (
	"fmt"
	"os"
)

func main() {

	// Show help if no arguments
	if len(os.Args) == 1 {
		printHelp()
		return
	}

	var insert string
	order := false
	var text string

	for _, arg := range os.Args[1:] {

		// Help flags
		if arg == "-h" || arg == "--help" {
			printHelp()
			return
		}

		// Insert flags
		if len(arg) > 9 && arg[:9] == "--insert=" {
			insert = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insert = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			text = arg
		}
	}

	// Combine
	result := text + insert

	// If order flag exists → sort manually
	if order {
		r := []rune(result)

		for i := 0; i < len(r); i++ {
			for j := 0; j < len(r)-1; j++ {
				if r[j] > r[j+1] {
					r[j], r[j+1] = r[j+1], r[j]
				}
			}
		}

		result = string(r)
	}

	fmt.Println(result)
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("         This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("         This flag will behave like a boolean, if it is called it will order the argument.")
}