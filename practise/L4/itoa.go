
package practise
import(

)
func Itoa(n int) string {

	if n == 0 {
		return "0"
	}

	res:= ""

	sign := ""

	if n < 0 {
		n = - n
		sign = "-"
	}

	for n > 0 {
		digits := n %10 

		res= string (digits + '0') + res

		n/= 10
	}

	return sign + res 

}