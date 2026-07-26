package practise
import(

)

func HashCode(dec string) string {

	res:= ""

	length := len(dec)

	for _, ch:= range dec {

		hash := (int(ch) + length)% 127

		if hash < 32 {
			hash = hash + 33
		}

		res+= string(rune(hash))
	}
	return res
}