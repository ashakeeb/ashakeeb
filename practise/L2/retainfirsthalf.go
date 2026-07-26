package practise
import()

func RetainFirstHalf(str string) string {

	if len(str) == 0 {
		return ""
	}
	if len(str) == 1 {
		return str
	}

	r := []rune(str)

	end := len(r)/2

	return string(r[:end])

}