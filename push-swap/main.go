package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: no numbers provided")
		return
	}
	args := os.Args[1:]

	if len(args) == 1 {
		args = strings.Fields(args[0])
	}
	var numbers []int
	for _, arg := range args {
		num, err := strconv.Atoi(arg)

		if err != nil {
			fmt.Println("Invalid number:", arg)
			return
		}

		numbers = append(numbers, num)
	}

	if hasDuplicates(numbers) {
		fmt.Println("Error: duplicate numbers")
		return
	}

	if isSorted(numbers) { // if true

		return
	}

	if len(numbers) == 2 {
		instruction := sortTwo(&numbers)

		if instruction != "" {
			fmt.Println(instruction)
		}
		return
	}

	if len(numbers) == 3 {
		instructions := sortThree(&numbers)

		for _, instruction := range instructions {
			fmt.Println(instruction)
		}
		return
	}
	if len(numbers) == 4 {
		var stackB []int

		instructions := sortFour(&numbers, &stackB)

		for _, instruction := range instructions {
			fmt.Println(instruction)
		}
		return
	}
	if len(numbers) == 5 {
		var stackB []int

		instructions := sortFive(&numbers, &stackB)

		for _, instruction := range instructions {
			fmt.Println(instruction)
		}
		return
	}
	if len(numbers) > 5 {
		var stackB []int

		instructions := radixSort(&numbers, &stackB)

		for _, instruction := range instructions {
			fmt.Println(instruction)
		}
		return
	}
}
