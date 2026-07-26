package practise
import()

func CamelToSnakeCase(s string) string{

	if s == "" {
		return ""
	}
	
	for i:=0; i < len(s); i++{

		c := s[i]

		if c >= '0' && c <= '9' {
			return s
		}

		if i == len(s)-1 && c >= 'A' && c <= 'Z' {
			return s
		}
		
		if i > 0 && s[i-1] >= 'A' && s[i-1] <= 'Z' {
			if c >= 'A' && c <= 'Z' {
				return s
			}
		}
	}
	res:= ""// build new string

	for i:= 0; i <len(s); i++{
		c := s[i]

		if i !=0 && c >= 'A' && c <= 'Z' {
			res += "_"
		}
		res += string(c)
	}
	return res
}