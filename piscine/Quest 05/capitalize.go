package piscine

import (

)



func Capitalize(s string) string {

	res:= ""
	for i := 0; i <len(s); i++ {
		ch := s[i]
		
		// check if start of word: first char or pervious non-alphabatic
		if i == 0 || !(s[i-1] >= 'a' && s[i-1] <= 'z' ||
						s[i-1] >= 'A' && s[i-1] <= 'Z' ||
						s[i-1] >= '0' && s[i-1] <= '9'){
							
							// Uppercase if Lowercase
							if ch >= 'a' && ch <= 'z' {
								ch = ch - 32
							}

						} else {
							
							//Lowercase if Uppercase
							if ch >= 'A' && ch <= 'Z'{
								ch = ch + 32
							}

						}
						res += string(ch)
	}
	
	return res
}