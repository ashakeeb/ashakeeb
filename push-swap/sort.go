package main

import (
	"sort"
	"push-swap/operations"
)

func sortTwo(stackA *[]int) string {
	if (*stackA)[0] > (*stackA)[1] {
		operations.Sa(*stackA)
		return "sa"
	}

	return ""
}
func sortThree(stackA *[]int) []string {
	var instructions []string

	a := (*stackA)[0]
	b := (*stackA)[1]
	c := (*stackA)[2]

	if a > b && a > c {
		operations.Ra(stackA)
		instructions = append(instructions, "ra")

	} else if b > a && b > c {
		operations.Rra(stackA)
		instructions = append(instructions, "rra")
	}
	if (*stackA)[0] > (*stackA)[1] {
		operations.Sa(*stackA)
		instructions = append(instructions, "sa")
	}
	return instructions
}
func findSmallest(numbers []int) int {
	smallestIndex := 0

	for i := 1; i < len(numbers); i++ {
		if numbers[i] < numbers[smallestIndex] {
			smallestIndex = i
		}
	}

	return smallestIndex
}
func moveSmallestToTop(stackA *[]int) []string {
	index := findSmallest(*stackA)
	var instructions []string

	if index <= len(*stackA)/2 {
		for i := 0; i < index; i++ {
			operations.Ra(stackA)
			instructions = append(instructions, "ra")
		}
	} else {
		for i := 0; i < len(*stackA)-index; i++ {
			operations.Rra(stackA)
			instructions = append(instructions, "rra")
		}
	}

	return instructions
}
func sortFour(stackA, stackB *[]int) []string {
	var instructions []string

	moves := moveSmallestToTop(stackA)
	instructions = append(instructions, moves...)

	operations.Pb(stackA, stackB)
	instructions = append(instructions, "pb")

	moves = sortThree(stackA)
	instructions = append(instructions, moves...)

	operations.Pa(stackA, stackB)
	instructions = append(instructions, "pa")

	return instructions
}
func sortFive(stackA, stackB *[]int) []string {
	var instructions []string

	// Move the smallest number to B
	moves := moveSmallestToTop(stackA)
	instructions = append(instructions, moves...)

	operations.Pb(stackA, stackB)
	instructions = append(instructions, "pb")

	// Move the next smallest number to B
	moves = moveSmallestToTop(stackA)
	instructions = append(instructions, moves...)

	operations.Pb(stackA, stackB)
	instructions = append(instructions, "pb")

	// Sort the remaining three numbers
	moves = sortThree(stackA)
	instructions = append(instructions, moves...)

	// Bring the two smallest numbers back
	operations.Pa(stackA, stackB)
	instructions = append(instructions, "pa")

	operations.Pa(stackA, stackB)
	instructions = append(instructions, "pa")

	return instructions
}

func indexNumbers(numbers []int) []int {
	sorted := append([]int{}, numbers...)

	sort.Ints(sorted)

	indexes := make(map[int]int)

	for i, num := range sorted {
		indexes[num] = i
	}

	result := make([]int, len(numbers))

	for i, num := range numbers {
		result[i] = indexes[num]
	}

	return result
}
func getBit(num, bit int) int {
	return (num >> bit) & 1 //shifts the bits to the right.
}

// Radix Sorting
func radixSort(stackA, stackB *[]int) []string {
	indexed := indexNumbers(*stackA)

	rankByValue := make(map[int]int)

	for i, value := range *stackA {
		rankByValue[value] = indexed[i]
	}

	maxBits := 0

	for (1 << maxBits) < len(*stackA) {
		maxBits++
	}
	var instructions []string

	for bit := 0; bit < maxBits; bit++ {
		size := len(*stackA)
		for i := 0; i < size; i++ {
			rank := rankByValue[(*stackA)[0]]
			if getBit(rank, bit) == 0 {

				operations.Pb(stackA, stackB)
				instructions = append(instructions, "pb")

			} else {
				operations.Ra(stackA)
				instructions = append(instructions, "ra")

			}

		}
		for len(*stackB) > 0 {
			operations.Pa(stackA, stackB)
			instructions = append(instructions, "pa")
		}

	}
	return instructions

}
