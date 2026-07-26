package piscine
import (

)

func Atoi(s string) int {
 if s == "" {
		return 0
	}

	result := 0
	sign := 1
	start := 0

	// Check for optional sign
	if s[0] == '-' {
		sign = -1 // store neg - for final use
		start = 1 //skip - start from S[1]
	} else if s[0] == '+' {
		start = 1 // skip + start from S[1]
	}

	for i := start; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			// Stop at first non-digit
			return 0
		}
		result = result*10 + int(ch-'0')
	}

	return result * sign
}