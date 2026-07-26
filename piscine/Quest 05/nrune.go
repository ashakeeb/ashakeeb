package piscine
import (

)

func NRune(s string, n int) rune {

	r := []rune(s)

	if n < 0 || n > len(r) {
		return 0
	}

 for  i:=0; i < len(r); i++ {

	return r[n-1]
 }

 return 0
}