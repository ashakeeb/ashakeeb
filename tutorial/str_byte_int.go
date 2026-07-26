package main

import (
	"fmt"
)

func AddHashAfterB(str string) string {

	var res string

	for _, ch := range str {
		 res += string(ch)
		if ch == 'h' {
			res = res + "#"

		}
		if ch == 'e' {
			res = res + " "

		}
	}

	return res

}

func main() {
	str := "hello World"
	fmt.Println(AddHashAfterB(str))
}
