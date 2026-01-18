package piscine

func Sqrt(num int) int {
	if num < 0 {
		return 0
	}
	for i := 0; i*i <= num; i++ {
		if i*i == num {
			return i
		}
	}

	return 0
}
