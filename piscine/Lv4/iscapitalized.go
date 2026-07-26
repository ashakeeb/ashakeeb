package piscine
import(

)
func IsCapitalized(s string)bool{
	if s == "" {
		return false
	}
	for i:= 0; i < len(s); i++{
		if i == 0 || s[i-1] == ' ' {// start of word and short circuit
			if s[i] >= 'a' && s[i] <= 'z' {
				return false
			}
		}
	}

	return true
}