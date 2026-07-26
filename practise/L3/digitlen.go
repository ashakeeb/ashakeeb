package practise
import()

func DigitLen(n, base int) int {

	if base < 2 || base > 36 {
		return -1
	}
	if n < 0 {
		n = -n
	}
	count:=0 //returns the times n/base till n == 0 means count

	for n > 0 {
		n = n/ base

		count++
	}
	return count

}