package piscine

import (
	
)

func CamelToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	// validation
	for i := 0; i < len(s); i++ {
		c := s[i]

		// only letters allowed
		if  c >= '0' && c <= '9'  {
			return s
		}

		// must not end with uppercase
		if i == len(s)-1 && c >= 'A' && c <= 'Z' {
			return s
		}

		// no two uppercase letters in a row
		if i > 0 && c >= 'A' && c <= 'Z' {
			if s[i-1] >= 'A' && s[i-1] <= 'Z' {
				return s
			}
		}
	}

	// conversion (KEEP original case)
	result := ""
	for i := 0; i < len(s); i++ {
		c := s[i]

		if c >= 'A' && c <= 'Z' && i != 0 {
			result += "_"
		}
		result = result + string(c)
	}

	return result
}

