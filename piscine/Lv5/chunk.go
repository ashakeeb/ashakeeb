package piscine

import "fmt"

func Chunk(slice []int, size int) {
	if slice == nil || size <= 0 {
		fmt.Println()
		return // stop compiler panic
	}

	chunks := [][]int{}

	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])

	}
	fmt.Println(chunks)
}
