package main
import(
	"os"
	"github.com/01-edu/z01"
)

func main(){

	if len(os.Args) != 3 {
		return
	}
	s1:= os.Args[1]
	s2:= os.Args[2]
	

	i:=0

	for j:=0; j < len(s2); j++{ // scan througth 2 arguments for odered char
		if s1[i] == s2[j]{						// similarites
			i++
			}
		
		if i == len(s1){
			break
			}
		}
		if i == len(s1) {
		for _, r := range s1 {
		z01.PrintRune(r)
		} 
			
		z01.PrintRune('\n') // keep inside loop to display nothing when no word match
	}
	
}
	
