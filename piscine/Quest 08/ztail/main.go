package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 4 {
		return
	}
	if os.Args[1] != "-c" {
		return
	}

	n, _ := strconv.Atoi(os.Args[2])
	files := os.Args[3:]
	errorFound := false

	for i, name := range files {

		if len(files) > 1 {
			if i > 0 {
				fmt.Println()
			}
			fmt.Println("==> " + name + " <==")
		}

		data, err := os.ReadFile(name)
		if err != nil {
			fmt.Println(err)
			errorFound = true
			continue
		}

		start := len(data) - n
		if start < 0 {
			start = 0
		}

		fmt.Print(string(data[start:]))
	}

	if errorFound {
		os.Exit(1)
	}
}
