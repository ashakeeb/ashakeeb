package practise

import (
	"strconv"
)

func ZipString(s string) string {
	if s == "" {
		return ""
	}

	res := ""
	count := 1

	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			count++
		} else {
			res += strconv.Itoa(count) + string(s[i-1])

			count = 1
		}
	}
	res += strconv.Itoa(count) + string(s[len(s)-1])

	return res
}
