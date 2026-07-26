package main
import(
 //"fmt"
 "github.com/01-edu/z01"
  )
  func ForEach(f func(int), a []int) {
    for _, v := range a {
      f(v)
    }
  }
  func PrintNbr(n int){
    z01.PrintRune(rune(n) + '0')
    
  }
  
  func main(){
    a := []int{1, 2, 3, 4, 5}
    ForEach(PrintNbr, a)
    z01.PrintRune('\n')
  }