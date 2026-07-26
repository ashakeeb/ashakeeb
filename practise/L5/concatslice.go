
package practise
import(

)
func ConcatSlice(slice1, slice2 []int) []int {
	if len(slice1) == 0 && len(slice2) == 0 {
		return nil
	}
	
	res:= []int{}

	res = append(slice1, slice2...)

	return res
}