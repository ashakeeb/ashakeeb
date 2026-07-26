package piscine
import(
	//"fmt"

)

func RevConcatAlternate(slice1, slice2 []int) []int{
	
if len(slice1) == 0 && len(slice2) == 0 {
		return []int{}
	}
	
	result:=[]int{}

    // find the longer length by making len(slice1) or len(slice2) to maxLen
    maxLen := len(slice1)
    if len(slice2) > maxLen {
        maxLen = len(slice2)
    }

    // iterate maxlen in reverse
    for i := maxLen - 1; i >= 0; i-- {
        if i < len(slice1) {
            result = append(result, slice1[i])
        }
		
        if i < len(slice2) {
            result = append(result, slice2[i])
        }
		
    }

    return result
}
