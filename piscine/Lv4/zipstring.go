package piscine

import(
 	"strconv"
)

	func ZipString(s string) string {

		if len(s) == 0 {
		return ""
		} //stop panic
		
	result := ""
	count := 1

	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] { // if i := 0 compiler panic must start with i :=1
			count++
		
	} else {
		result += strconv.Itoa(count) + string(s[i-1])
		count =1
		}
	}
	result += strconv.Itoa(count) + string(s[len(s)-1]) // this last  for character

	return result
}
