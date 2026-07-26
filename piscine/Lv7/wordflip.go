package piscine
import(
	

)
func WordFlip(str string) string {
	if len(str) == 0 {
		return "Invalid Output\n"
	}
  
	word:= []string{}
	
	i:= 0
	for i < len(str) {
		for i < len(str) && str[i] == ' ' {
			i++
		}
		start := i
		for i < len(str) && str[i] != ' ' {
			i++
		}
		if start < i {
			word =append(word, str[start:i])
			
		}
		
	}
	res:= ""
	for i := len(word) -1; i >=0; i-- {
				res+= word[i]
				if i > 0 {
					res += " "
				}
	}
	return res + "\n"
}

