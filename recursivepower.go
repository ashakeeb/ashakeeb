package piscine

import ()

func RecursivePower(num int, power int) int {

	if power == 0  {
		return 1
	
	} else if power < 0 {
		return 0
	}

	return num * RecursivePower(num, power-1)
}
