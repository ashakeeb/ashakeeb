package piscine
import(

)
func IsPrintable(s string) bool {
	for _, c := range s {
		if c <= 20 || c >= 127{
			return false
		}
	}
	return true
}