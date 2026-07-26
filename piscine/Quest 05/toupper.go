package piscine

import(

)

func ToUpper(s string) string{

	res:= ""

	for _, ch := range s {

		if ch >= 'a' && ch <= 'z'{

			res+= string(ch - 32) // change to from lower to upper case
			 
		} else {
			res+= string(ch)
		
		}

	}
	return res
}
