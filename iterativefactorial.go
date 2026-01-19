package piscine

import (

// "fmt"
)

// func main(){

// fmt.Println(IterativeFactorial(6))

//}

func IterativeFactorial(num int) int {
	res := 1

	if num < 0 || num > 20 { // checking non possible num snd overflows num (20)
		return 0
	} else {

		for i := 1; i <= num; i++ {
			res *= i
		}
		return res
	}
}
