package piscine

func IterativePower(num int, power int) int {
	res := 1
	if power < 0 || power > 20 {
		return 0
	} else {
		for i := 1; i <= power; i++ {
			res = res * num
		}
		return res
	}
}
