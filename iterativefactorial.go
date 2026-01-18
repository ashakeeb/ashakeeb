package piscine

import (

// "fmt"
)

// func main(){

//fmt.Println(IterativeFactorial(-1))
//}

func IterativeFactorial(num int) int {
	res := 1

	if num < 0 {
		return 0
	} else {

		for i := 1; i <= num; i++ {
			res *= i
		}
		return res
	}
}
