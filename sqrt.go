package piscine

import "math"

func Sqrt(num int) int {
	root := int(math.Sqrt(float64(num)))
	if root*root == num {
		return root
	}

	return 0
}
