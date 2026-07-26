package main
import(
  "fmt"
  )
  func AdvancedSortWordArr(a []string, f func(a, b string)int ){
    for i := 0; i < len(a); i++{ for j := i +1; j < len(a); j++ {
     if f(a[i] , a[j]) > 0 {
        a[i], a[j] = a[j], a[i]
      }
    }
    }
  }
  func Compare(a, b string) int{
    if a > b {
      return 1
    } else if a < b {
      return -1
    }
    return 0
  }
  
  func main(){
    result :=[]string{"a", "A", "1", "b", "B", "2", "c", "C", "3"}
	AdvancedSortWordArr(result, Compare)
	fmt.Println(result)
  }