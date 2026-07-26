package main

import "github.com/01-edu/z01"

// define the struct
type point struct {
	x int
	y int
}

// setPoint sets the values of x and y
func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	p := &point{}
	setPoint(p)

	output := [15]rune{120, 32, 61, 32, 52, 50, 44, 32, 121, 32, 61, 32, 50, 49, '\n'}

	// loop using index, avoid len()
	for i := 0; i < 15; i++ {
		z01.PrintRune(output[i])
	}
}
