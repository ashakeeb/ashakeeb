package piscine
import (


)
func IsPrime(nb int) bool {

	
	if nb < 2 {
		return false
	}

	for i := 2; i*i <= nb; i++ { // check all prime numbers 2,3,5.....
		if nb%i == 0 {
			return false
		}
	}

	return true
}
