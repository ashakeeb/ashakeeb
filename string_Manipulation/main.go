package main

import (
	"fmt"
)

func main() {
	str := "hello my aname is Shakeeb"

	arr := []rune(str)

	fmt.Println(string(arr))

	arr[0] = 'k'

	fmt.Println(string(arr))
}
