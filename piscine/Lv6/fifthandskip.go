package piscine
import(
	"fmt"
	
)

func FifthAndSkip(str string) string {

	if len(str) < 5 {
		return "Invalid Input\n"
	}
	if len(str) == 0 {
		return "\n"
	}

	clean := ""

	// Remove spaces
	for _, ch := range str {
		if ch != ' ' {
			clean += string(ch)
		}
	}

	res := ""
	count := 0
	runes := []rune(clean)// to handle unicode char like £

	

	for i := 0; i < len(runes); i++ {
		
		if count == 5 {
			count = 0
		
			if i != len(runes)-1 {
				res += " "
				
			}

			i++ // Skip the next character(i=6)
		}
		res += string(runes[i]) 
		count++
	}

	return res + "\n"
}
func main() {
	fmt.Print(FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
	fmt.Print(FifthAndSkip("This is a short sentence"))
	fmt.Print(FifthAndSkip("1234"))
	fmt.Print(FifthAndSkip("e 5£ @ 8* 7 =56 ;"))
}