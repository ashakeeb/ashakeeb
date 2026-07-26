package piscine
import (
	
)

func FirstWord(s string) string {


	res := ""

	for i := 0; i < len(s); i++ {

		if s[i] != ' ' {

			res = res + string(s[i])

		} else if s[i] ==  ' ' && res != "" {
			break
		}
	}
	return res + "\n"

}

