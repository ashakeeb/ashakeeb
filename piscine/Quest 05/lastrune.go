package piscine
import(

)

func LastRune(s string ) rune {

	r := []rune(s)

	for i:= len(r)-1 ; i > 0; i--{
	
		return r[i]
	}
	return 0
}