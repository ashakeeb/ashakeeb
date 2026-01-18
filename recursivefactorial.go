package piscine
import(


) 

//  "fmt"


// func main(){

// fmt.Println(RecursiveFactorial(6))

// }



func RecursiveFactorial(num int) int {
	if num == 0 || num == 1 || num > 20 { // checking non possible num snd overflows num (20)
		return 1
	} else {
		return num * RecursiveFactorial(num-1)
	}
}
