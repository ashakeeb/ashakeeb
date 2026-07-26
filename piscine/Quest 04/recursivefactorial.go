package piscine
import(

)

func RecursiveFactorial(nb int) int {

	result := 0

		if nb < 0 {
		return 0}


		if nb == 0 { // stop recursion i.e. edge case 
			return 1
		}
		if nb > 21 {
			return 0
		}

	result= nb* RecursiveFactorial(nb -1)

	return result
}