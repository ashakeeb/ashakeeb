package practise
import(

)

func LastWord(s string) string{

	res:= ""

	for i:= len(s)-1; i >=0 ; i--{

		if s[i] != ' ' {
			res = string(s[i]) + res
		}

		if s[i] == ' ' && res != "" {
			break
		}
		
	}
	return res + "\n"

}