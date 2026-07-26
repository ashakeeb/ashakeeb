package piscine
import (

)

func BasicAtoi2(s string) int {
 res := 0

 for _, ch := range s {

		if ch < '0' || ch > '9'{ // only number accepted
		return 0
		} else {

		res = res*10 + int(ch - '0')
		 }
	}
 return res
}