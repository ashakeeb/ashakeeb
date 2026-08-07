package main
import(
	"os"
	"fmt"
	"strconv"

)
func main(){
	if len(os.Args) != 3 {
		fmt.Println("usage: go run . input.txt output.txt")
		return
	}
	file, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading file:" , err)
		return
	}
	output:= Process(string(file))

	err = os.WriteFile(os.Args[2], []byte(output+"\n") , 0o644)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}

}

func Process(str string) string{
 res:= ""

 for i := 0; i < len(res); i++ {
	start, end := FindPreviousWord(res)
	cmd, i := command(str, i)

 }
 return res
}

//Helper functions
func FindPreviousWord(str string) (int, int){
	end := len(str) -1

	for end >=0 && str[end] == ' ' {
		end-- //move backward to find the last char
	}
	start := end 
	for start >= 0 && str[start] != ' ' {
		start--//move backward to find the space before the word
	}
	start++// move from that space to the first char
	return start ,end 
}
func command(s string, i int) ( string, int){
	//(cap)
	if i+4 < len(s) &&
	  	s[i] == '(' &&
		s[i+1] == 'c' &&
		s[i+2] == 'a' && 
		s[i+3] == 'p' &&
		s[i+4] == ')'{
			return "cap", 5

	}
	// (cap, 6)
	if i+7 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'c' &&
		s[i+2] == 'a' &&
		s[i+3] == 'p' && 
		s[i+4] == ',' && 
		s[i+5] == ' ' &&
		s[i+6] >= '1' &&
		s[i+6] <= '9' &&
		s[i+7] == ')'{
			return "cap" , 8
	}

	// (up)
	if i+3 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'u' &&
		s[i+2] == 'p' &&
		s[i+3] == ')'{
			return "up" , 4
		}
			
	// (up, 2)
	if i+6 < len(s)&&
	s[i] == '(' &&
	s[i+1] == 'u' &&
	s[i+2] == 'p' &&
	s[i+3] == ',' &&
	s[i+4] == ' ' &&
	s[i+5] >= '1' &&
	s[i+5] <= '9' &&
	s[i+6] == ')'{
		return "up" , 7
			}
	
	return "", 0

}

