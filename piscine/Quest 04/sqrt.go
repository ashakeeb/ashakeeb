package piscine
import (

)

func Sqrt(nb int) int {
	if nb < 0 {
		return 0
	}
	
	for i := 0; i*i <= nb; i++ { // way to find squre root
		if i*i == nb {
			return i
		}
	}
	return 0
}

 
