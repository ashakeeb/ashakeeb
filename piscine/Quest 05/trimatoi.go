package piscine
import(

)


func TrimAtoi(s string) int {
	result := 0
	sign := 1


	for i := 0; i < len(s); i++ {
		
		ch :=s[i]
		// check minus anywhere in the string including at begining
		if   ch == '-' && result == 0{
			sign = -1
			continue
		}

		if ch >= '0' && ch <= '9' {
			
			result = result*10 + int(ch-'0')
		}
	}

	return result * sign
}



// for i := start; i < len(s); i++ {
	// 	ch := s[i]
	// 	 if s[i] >= '0' && s[i] <= '9'{
		
	// 		result = result*10 + int(ch-'0')


	// 	}