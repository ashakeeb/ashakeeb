package main

import (
	"fmt"
)

func LowerUpper(str string) string {
	var res string

	if str == "" {

		return "\n"
	}

	for i := 0; i < len(str); i++ {
		ch := str[i]

		if ch >= 'A' && ch <= 'Z' {
			ch = ch + 32
		}
		res =  res + string(ch)
 
		

	}
		

	return res

}
func main() {

	fmt.Println(LowerUpper("Hello World"))
	fmt.Println(LowerUpper(""))
	

}
