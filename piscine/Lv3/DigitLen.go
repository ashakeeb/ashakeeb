
package piscine

import (

)

	func DigitLen(n, base int) int {
		if base < 2 ||  base > 36 { // base must be between 2 and 36
			return -1
		}

	if n < 0 {
	n = -n // if n negative make positive
	}
	
	count:= 0
	
		for n > 0 {
		n = n/ base
		
		count++
		}
	return count

}
	
