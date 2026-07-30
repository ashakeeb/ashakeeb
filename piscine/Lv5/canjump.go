package piscine

import (
	"fmt"
)

func CanJump(input []uint) bool {
	if len(input) == 0 {
		return false
	}
	if len(input) == 1 {
		return true
	}

	pos := 0 // flexible indexing to contorl i

	for pos < len(input) {
		if pos == len(input)-1 {
			return true
		}
		fmt.Println(pos)
		if input[pos] == 0 {
			return false
		}

		pos = pos + int(input[pos])
	}
	return false // when loop never reached the finished
}
