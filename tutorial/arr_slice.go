package main

import "fmt"

func main() {

	var s []int = []int{1,2,4,5,67,8,98,0}

	for i := 0; i< len(s); i++ {
		fmt.Println(s[i])
	}
	 
}