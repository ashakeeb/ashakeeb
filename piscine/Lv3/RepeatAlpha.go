package piscine

import(
	

)

func RepeatAlpha(str string) string {

	
	result := ""
	for _, ch := range str {

		count := 1 // keep inside the loop to reset couunt for each character
		if ch >= 'a' && ch <= 'z' {

			count = int(ch -'a' + 1) 
		} 
		
		if ch >= 'A' && ch <= 'Z' {

			count = int(ch - 'A' + 1) 
		}
		for i :=0; i < count; i++ { // keep inside outter loop. count is digits
			
			result += string(ch)
		}

	} 
	return result
	
}
