package practise

import (
	"fmt"
)

func Chunk(slice []int, size int) {
	if size == 0 || slice == nil {
		fmt.Println()
		return

	}
	chunk := [][]int{}

	for i := 0; i < len(slice); i += size {

		end := i + size

		if end > len(slice) {
			end = len(slice)
		}
		chunk = append(chunk, slice[i:end])
	}

	fmt.Println(chunk)
}
