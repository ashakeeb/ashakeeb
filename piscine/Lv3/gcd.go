package piscine
import (

)
func Gcd(a, b uint) uint {
	 
if a == 0 || b == 0 {
		return 0
	 }

	for b != 0 {
	 
		a = a % b
		a, b = b, a
	}
	return a
	
}

