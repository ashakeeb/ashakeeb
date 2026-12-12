package main

import (
	"fmt"
)

func change(x *int) {
	*x = 20
}

func main() {
	x := 10
	fmt.Println(x)
	change(&x)

	fmt.Println(x)
}
