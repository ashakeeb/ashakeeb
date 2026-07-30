package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}

	size := max - min
	result := make([]int, size)

	for i := 0; i < size; i++ {
		result[i] = min + i // give me the vale index 0 which is 5
	}
	return result
}
