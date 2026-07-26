package piscine
import()

func AlphaCount(s string) int {

	if s == "" {
		return 0
	}
 count := 0
	for _, ch := range s {

		if ch >= 'a' && ch <= 'z' || ch >='A' && ch <= 'Z' {
			count++
		}
	}
	return count

}