package main
import(
	"os"
	//"fmt"
	"github.com/01-edu/z01"
)
func main(){
	args:= os.Args[0]

	lastslash := -1
	
	for index, char := range args {
		if char == '/' {
			
			lastslash = index
		}
	}
	
	for _, ch := range args[lastslash+1:] {
		z01.PrintRune(ch)
	} 
	z01.PrintRune('\n')
}
	
	