package piscine

func RecursiveFactorial(num int) int {
	if num < 0 || num > 20 {
		return 0
	} else if num == 0 || num == 1 {
		return 1
	}

	return num * RecursiveFactorial(num-1)
}
