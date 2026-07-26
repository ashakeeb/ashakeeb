package main
import(
	"os"
	"github.com/01-edu/z01")

	func main(){

		if len(os.Args) != 2 {
			z01.PrintRune('0')
			z01.PrintRune('\n')
			return
		}

		num, ok := Atoi(os.Args[1])

			if num <= 0 || !ok {
				z01.PrintRune('0')
				z01.PrintRune('\n')
				return

			}

			sum:= 0

			for i:= num; i >=2; i--{
				if Isprime(i){
					sum= sum + i
				}
			}
		
			PrintInt(sum)
			z01.PrintRune('\n')
	}

	func Atoi(s string)(int, bool){
		
		n:=0

		for _, ch := range s {
			if ch < '0' || ch > '9' {
				return 0, false
			}
			n = n*10 + int(ch - '0')
		}
		return n, true

	}

	func Isprime(n int)bool{

		if n < 2 {
			return false
		}

		for i := 2; i < n; i++{
			if n%i == 0 {
				return false
			}
		}
		return true
	}

	func PrintInt(n int){
		if n== 0{
			z01.PrintRune('0')
			return
		}

		if n < 0 {
			n =-n
		}

		res:= ""

		for n > 0 {
		digits := n%10

		res = string(digits + '0') + res 

		n/= 10
	}
	for _, r := range res{
		z01.PrintRune(r)
		}
		
	}
