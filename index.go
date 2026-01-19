package piscine

func Index(s string, toFind string) int {
	arr1 := []rune(s)
	arr2 := []rune(toFind)

	for i := range arr1 {
		if len(arr1[i:]) >= len(arr2) && string(arr1[i:i+len(arr2)])== toFind {
			return i
		}
	}
	return -1
} 

