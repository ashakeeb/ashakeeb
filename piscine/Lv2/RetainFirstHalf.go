package piscine
import(

)
	func RetianFirstHalf(str string) string {
	
	r:=[]rune(str)

	end := len(r)/2

	if len(r) == 1 {
		return str
	}

	if len(r) == 0 {
		return ""
	}
		return string(r[:end])
}



