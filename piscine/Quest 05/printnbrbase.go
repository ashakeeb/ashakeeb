package piscine
import(
 "github.com/01-edu/z01"
)

func PrintNbrBase(nbr int, base string) {

	for i := 0; i <len(base); i++ {
		for j:= i +1; j < len(base); j++ {
			if base[i] == base[j] {			
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			
			}

		}
	}
	
	if len(base) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	if len(base) > 0 && base[0] == '+' || base[0] == '-' {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
        z01.PrintRune('-')
        nbr = -nbr
    }
	baseLen := len(base)
	if nbr >= baseLen {
		PrintNbrBase(nbr/baseLen, base ) // recursion loop
	}
	z01.PrintRune(rune(base[nbr%baseLen]))
	
}

// func main() {
// 	piscine.PrintNbrBase(125, "0123456789")
// 	z01.PrintRune('\n')
// 	piscine.PrintNbrBase(-125, "01")
// 	z01.PrintRune('\n')
// 	piscine.PrintNbrBase(125, "0123456789ABCDEF")
// 	z01.PrintRune('\n')
// 	piscine.PrintNbrBase(-125, "choumi")
// 	z01.PrintRune('\n')
// 	piscine.PrintNbrBase(125, "aa")
// 	z01.PrintRune('\n')
// }
 

