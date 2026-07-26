package piscine
import()


func Index(s string, toFind string) int {
	arr1 := []rune(s)
	arr2 := []rune(toFind)

	for i := range arr1 {
		if len(arr1[i:]) >= len(arr2) && string(arr1[i:i+len(arr2)]) == toFind {
			return i // returnig Idex(i) position
		}
	}
	return -1
}





// func Index(s string, toFind string) int { another code version

	
// 	for i:=0; i < len(s); i++ {
// 		for j := 0; j < len(toFind); j++ {

// 			if toFind[j] >= 'A' && toFind[j] <= 'Z' {
// 				return -1
// 			}


// 			if s[i+j] == toFind[j] {
// 				return i
				
// 			}  
// 		}
// 	}
// 	return 0
// }
