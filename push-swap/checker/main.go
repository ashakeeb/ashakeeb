package main

import (
	"bufio"
	"fmt"
	"os"
	"push-swap/operations"
	"strconv"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}
	if len(args) == 1 {
		args = strings.Fields(args[0])
	}

	stackA := []int{}

	for _, arg := range args {
		num, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error")
			return
		}

		stackA = append(stackA, num)
	}
	if hasDuplicates(stackA) {
		fmt.Fprintln(os.Stderr, "Error")
		return
	}
	stackB := []int{}

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		instruction := scanner.Text()

		switch instruction {
		case "sa":
			operations.Sa(stackA)
		case "sb":
			operations.Sb(stackB)
		case "ss":
			operations.Ss(stackA, stackB)
		case "pa":
			operations.Pa(&stackA, &stackB)
		case "pb":
			operations.Pb(&stackA, &stackB)
		case "ra":
			operations.Ra(&stackA)
		case "rb":
			operations.Rb(&stackB)
		case "rr":
			operations.Rr(&stackA, &stackB)
		case "rra":
			operations.Rra(&stackA)
		case "rrb":
			operations.Rrb(&stackB)
		case "rrr":
			operations.Rrr(&stackA, &stackB)
		default:
			fmt.Fprintln(os.Stderr, "Error")
			return
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		return
	}
	if isSorted(stackA) && len(stackB) == 0 {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}

}
func isSorted(stackA []int) bool {
	for i := 0; i < len(stackA)-1; i++ {
		if stackA[i] > stackA[i+1] {
			return false
		}
	}

	return true
}
func hasDuplicates(numbers []int) bool {
	for i := 0; i < len(numbers); i++ {
		for j := i + 1; j < len(numbers); j++ {
			if numbers[i] == numbers[j] {
				return true
			}
		}
	}

	return false
}
