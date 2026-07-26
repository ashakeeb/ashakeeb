package main

import(
	"os"
	"github.com/01-edu/z01"
	

)

func isSpace(c byte) bool{
		return  c == ' ' || c == '\t' 
	}	

func main(){
	if len(os.Args) !=2 {
		z01.PrintRune('\n')
		return
	}

	str := os.Args[1]
	i:= 0 

	//1. skip leading space/tab
	for  i < len(str) && isSpace(str[i]){
		i++
	}
	
	firstword := true
	
	// If not first word, print 1 spaces before next word
	for i <len(str){ // nested loop
		

		if !firstword{
			z01.PrintRune(' ')
		}
		
		// 2. Print the word
		for i < len(str) && !isSpace(str[i]){
			z01.PrintRune(rune(str[i]))
			i++

		}
		firstword = false
		// 3. Skip spaces/tabs after the last word (tab)
		for i < len(str) && isSpace(str[i]){
			i++
			
		}
	}

	z01.PrintRune('\n')
}