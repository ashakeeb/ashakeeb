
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
	if err != nil || num <= 1 {// check if it's a valid integer and greater than 1
	
		return
	}

	first := true
	n := num

	for i := 2; i <= n; i++ { // check for factors from 2 to n // outter loop
		for num%i == 0 { // 👈 keep dividing by same i

			if !first { // print * before next factor if it's not the first factor
				fmt.Print("*")
			}
			fmt.Print(i)
			num /= i      // divide num by i to check for next factor
			first = false // mark that we've printed the first factor
		}
	}

	fmt.Println() // if fmt.Println() inside the outter loop the output is wrong. 
				// It must be outside the loop to print the entire factorization on one line
}
