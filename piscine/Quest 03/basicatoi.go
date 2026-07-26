package piscine
import (

)


func BasicAtoi(s string) int {
 res := 0

 for _, ch := range s {
		
	res = res*10 + int(ch - '0')
	}
	
 return res
}