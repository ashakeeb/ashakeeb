package main
import(
    "os"
    "github.com/01-edu/z01"
)

func main(){
    if len(os.Args) != 3{
    return 
}
s1:= os.Args[1]
s2:= os.Args[2]

i:= 0
for j:=0; j < len(s2); j++ {

    if i == len(s1){ // count i == len(s1) = 3 then stop 
        break
    }
        if s1[i]== s2[j] {

            i++ // count
        }
    }
    if i == len(s1) {
        z01.PrintRune('1')

    }else {
        z01.PrintRune('0')
    }
    z01.PrintRune('\n')
}

