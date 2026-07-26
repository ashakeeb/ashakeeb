package main

import(
	"os"
	"github.com/01-edu/z01"

)

func isSpace(c byte) bool{
	return 	 c == ' ' || c == '\t' 
}
	

func main(){
	if len(os.Args) !=2 {
		return
	}

	str := os.Args[1]
	i:= 0 // check first character
	firstword := true
	
	//1. skip leading space/tab
		for  i < len(str) && isSpace(str[i]){
			i++
			}


	// If not first word, print 3 spaces before next word
	for i <len(str){

		if !firstword{
			z01.PrintRune(' ')
			z01.PrintRune(' ')
			z01.PrintRune(' ')
			
		}
		// 2. Print the word
		for i < len(str) && !isSpace(str[i]){
			z01.PrintRune(rune(str[i]))
			i++

		}
		firstword = false
		// 3. Skip spaces/tabs between words
		for i < len(str) && isSpace(str[i]){
			i++
		}
	}

	z01.PrintRune('\n')
}