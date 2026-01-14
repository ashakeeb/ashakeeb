package piscine

func BasicAtoi(s string) int {
	var i int
	for _, arr := range s {
		i = i*10 + int(arr-'0')
	}

	return i
}
