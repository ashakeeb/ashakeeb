package piscine

import(

)

func AtoiBase(s string, base string) int {

	result := 0
	baseLen:= len(base)
	
	if len(s) == 0 {
	return 0
	 }
    if len(base) < 2 {
		return 0
	}
	if len(base) > 0 && base[0] == '-' || base[0] == '+' {
		return 0
	}
	for i :=0; i < len(base); i++ {
		for j := i+1; j < len(base); j++ {
			if base[i] == base [j] {
				return 0
			}

		}
	}
		for i := 0; i < len(s); i++ {
		digit := -1
		for j := 0; j < baseLen; j++ {
			if s[i] == base[j] {
				digit = j
				break
			}
		}
		if digit == -1 {
			// invalid character for the base so the string is not vaild
			return 0
		}
		result = result*baseLen + digit
	}


 return result
}
