package main
import (

    "os"
    "github.com/01-edu/z01"

    )

func main() {

    if len(os.Args) != 4 {

        return 
    }

    str := os.Args[1]

    search :=[]rune(os.Args[2])
    replace :=[]rune(os.Args[3])

    if len(search) != 1 || len(replace) != 1 {
        
        return 
    }

    for _, ch := range str {

        if ch == search[0] {
            z01.PrintRune(replace[0])
    
        } else {
                z01.PrintRune(ch)
            }
        }
        z01.PrintRune('\n')
    }
