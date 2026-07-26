package piscine
import(

)
func IsNumeric(s string) bool{

	for _, ch := range s {
		 if ch <'0' || ch > '9' {
			return false
		 }
	}
	return true // false inside the loop and true outside

}