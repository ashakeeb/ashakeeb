package practise
import()

func RepeatAlpha(s string) string {

	
	res := ""

	for _, ch := range s {

		count:=1

		if ch >= 'a' && ch <= 'z' {
			count = int(ch - 'a' +1)
			
		}
		if ch >= 'A' && ch <= 'Z' {
			count = int(ch - 'A' +1)
		}

		for i :=0; i < count; i++ {

			res+= string(ch)

		}
	}
	return res
}