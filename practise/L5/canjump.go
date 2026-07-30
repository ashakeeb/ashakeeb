package practise

func CanJump(input []uint) bool {
	if len(input) == 0 {
		return false
	}
	if len(input) == 1 {
		return true
	}

	j := 0

	for j < len(input) { // loop through Jump values not i:=......
		if j == len(input)-1 {
			return true
		}
		if input[j] == 0 {
			return false
		}
		j += int(input[j])
	}

	return false
}

// package practise

// import (
// 	"fmt"

// 	//"piscine/piscine/Lv5"
// 	// "piscine/piscine/Lv8"
// 	"piscine/practise/L5"
// )

// func main() {
// 	input1 := []uint{2, 3, 1, 1, 4}
// 	fmt.Println(practise.CanJump(input1))

// 	 input2 := []uint{3, 2, 1, 0, 4}
// 	 fmt.Println(practise.CanJump(input2))

// 	input3 := []uint{0}
// 	fmt.Println(practise.CanJump(input3))

// 	input4 := []uint{1, 2, 3, 0, 2}
// 	fmt.Println(practise.CanJump(input4))

// 	// input5 := []uint{}
// 	// fmt.Println(piscine.CanJump(input5))
// }
