package main
import(
  "fmt")
  func Any(f func(string) bool, a []string) bool{
    for _, v := range a{
      if f(v){
      return true
      }
    }
    return false
  }
  func IsNumeric(s string) bool{
    if s == "" {
      return false
    }
    for _, r := range s {
      if r < '0' || r > '9' {
        return false
      }
    }
    return true
  }
  
  func main(){
    a1 := []string{"How", "are", "you"}
    a2 := []string{"This", "for", "4", "you"}
    result1 := Any(IsNumeric, a1)
    result2 := Any(IsNumeric, a2)
    fmt.Println(result1)
    fmt.Println(result2)
  }