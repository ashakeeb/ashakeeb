package practise
import(

)

func FindPrevPrime(nb int) int {

	if nb < 2 {
		return 0
	}

	for i:=nb; i >= 2; i-- {

		if Isprime(i) {
			 
			return i
		}
	}

	return 0

}

func Isprime(n int)bool{
	
	if n < 2 {
		return false
	}
	 for i :=2; i < n; i++{
		if n%i == 0 {

			return false
		}
	 }
	 return true
	
}