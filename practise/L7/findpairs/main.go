package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		return
	}
	s := os.Args[1]
	target := os.Args[2]

	if s[0] != '[' || s[len(s)-1] != ']' {
		fmt.Println("Invalid input.")
		return
	}
	s = strings.Trim(s, "[]")
	parts := strings.Split(s, ",")

	pairs := []int{}

	for _, p := range parts {
		p = strings.TrimSpace(p)
		num, err := strconv.Atoi(p)
		if err != nil {
			fmt.Println("Invalid number:", p)
			return
		}
		pairs = append(pairs, num)
	}
	targetSum, err := strconv.Atoi(target)
	if err != nil {
		fmt.Println("Invalid target sum.")
		return
	}
	sum := [][]int{}
	for i := 0; i < len(pairs); i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[i]+pairs[j] == targetSum {
				sum = append(sum, []int{i, j})
			}
		}
	}
	if len(sum) == 0 {
		fmt.Println("No pairs found.")
	} else {
		fmt.Printf("Pairs with sum %d:  %v\n", targetSum, sum)
	}
}
