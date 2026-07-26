package main
import(
  "fmt")
  func IsSorted(f func(a, b int) int, a []int) bool {
    for i :=0; i < len(a) -1; i++{
      if f(a[i], a[i+1]) > 0 { // ascending sort
        return false
      }
    }
    return true
  }
  func Compare (a, b int) int {
    return a - b // check pos or 0 or neg
  }
  
  func main(){
    a1 :=[]int{0, 1, 2, 3, 4, 5}
    a2 :=[]int{0, 2, 1, 3}
    result1 := IsSorted(Compare, a1)
    result2 := IsSorted(Compare, a2)
    fmt.Println(result1)
    fmt.Println(result2)
  }