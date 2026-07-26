package piscine
import(

)
func ConcatAlternate(slice1, slice2 []int)[]int{

   if len(slice1) == 0 && len(slice2) == 0 {
    return nil
   } 
   result := []int{}

   first := slice1
   second := slice2

   if len(slice2) > len(slice1){

    first = slice2
    second = slice1
   }
   i :=0 // do not use slice1 and slice2 below here
   for i <len(first) || i < len(second) {
    if i < len(first) {
        
        result =append(result,first[i])
    }
    if i < len(second) {
        result = append(result, second[i])
    }
    i++

   }

return result

}