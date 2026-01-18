package piscine

func RecursiveFactorial(num int) int {
	if num == 1 { // checking non possible num snd overflows num (20)
		return 1
	}
	return num * RecursiveFactorial(num-1)
}
