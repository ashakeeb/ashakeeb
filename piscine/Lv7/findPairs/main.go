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

	//"[1, 2, 3, 4, 5]"
	str := os.Args[1]
	if  str[0] != '[' || str[len(str)-1] != ']'{ // check for '[', ']' if a vaild slice of array
		fmt.Println("Invalid Input")
		return
	}
	// remove brackets
	str = strings.Trim(str, "[]") // "1, 2, 3, 4, 5"

	parts := strings.Split(str, ",") // []string{" 1", " 2", " 3", " 4", " 5"}

	var pairs []int 

	for _, p := range parts {
		p = strings.TrimSpace(p) // remove leading and trailing spaces
		n, err := strconv.Atoi(p)  // convert string to int
		if err != nil {
			fmt.Println("Invalid number:" , p)
			return
		}
		pairs = append(pairs, n) // []int{1, 2, 3, 4, 5}
	}

	targetSum, err := strconv.Atoi(os.Args[2]) // convert os.Args[2] from string to int
	if err != nil {
		fmt.Println("Invalid target sum")
		return
	}

	sum := [][]int{} // to store pairs of indices that sum up to targetSum
	

	for i := 0; i < len(pairs); i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[i]+pairs[j] == targetSum { // check if the sum of pairs at index i and j equals targetSum
				sum = append(sum, []int{i,j}) // append the pair of indices to the sum slice
			}
		}
	}
	if len(sum) ==0 {
		fmt.Println("No pairs found")
	} else {
	fmt.Printf("Pairs with sum %d: %v\n", targetSum, sum) // print the pairs of indices that sum up to targetSum
	}
		
	}