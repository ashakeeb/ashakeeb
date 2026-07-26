package piscine
import(

)

func ConcatSlice(slice1, slice2 []int) []int {

	if len(slice1) == 0 && len(slice2) == 0 {
		return nil
	}

	result:= []int{}

	result= append(slice1,slice2...) //merge 2 slices togather
	
	return result
}