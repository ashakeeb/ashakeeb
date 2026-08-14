package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go <text>")
		return
	}

	// Read banner file
	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	font := strings.Split(string(data), "\n")
	
	input := os.Args[1]

	var rows [8]string

	for i := 0; i < len(input); i++ {

		// Handle escaped \n
		//Inspect the "next" element in a slice or string.
		if input[i] == '\\' && i+1 < len(input) && input[i+1] == 'n' { //i+1 <len(input) stops panic
				if rows[0] != "" {
					printRows(rows)
					rows = [8]string{}
				} else {
					fmt.Println()
				}
				i++ //skip the 'n'
				continue //skips the rest of the loop body
			}
		// ASCII character index
		c := input[i]

		if c < ' ' || c > '~' {
			continue //if c[i] == \t(nonp-ritable) skip it and go for next char (c[i])
		}

		start := (int(c)-32)*9 + 1// 'A'--> (65-32)*9 +1 = 298 --> line (298) in standard.txt
		

		for line := 0; line < 8; line++ {
			rows[line] += font[start+line] //append rows = 298 + 299 +300....... for Ascii-Art
		}
		
	}

	// Print remaining rows
	if rows[0] != "" {
		printRows(rows)
	}
	
}

func printRows(rows [8]string) {
	for i := 0; i < 8; i++ {
		fmt.Println(rows[i])
	}
}
