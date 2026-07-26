
package practise
import(

)

func ConcatAlternate(slice1,slice2 []int) []int {

	if len(slice1) == 0 && len(slice2) == 0 {
		return nil
	}

	res:= []int{}
	first:= slice1
	second:= slice2

	if len(slice2) > len(slice1){
		first = slice2
		second = slice1

	}
	i :=0 
	for i < len(first) || i < len(second){
		if i < len(first){

			res = append(res, first[i])
		}

		if i < len(second){
			res = append(res, second[i])
		}

		i++

	}

	return res


}