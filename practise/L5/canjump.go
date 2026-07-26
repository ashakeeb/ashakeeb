package practise
import(
	
)

func CanJump(input []uint) bool {
	if len(input) == 0 {
		return false
	}
	if len(input) == 1 {
		return true
	}

	maxReach := 0

	for maxReach < len(input){ // loop through Jump values not i:=......
		if  maxReach == len(input)-1{
			return true
		}
		if input[maxReach] == 0 {
			return false
		}
		maxReach += int(input[maxReach])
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