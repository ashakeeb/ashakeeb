package main

import "fmt"


func ConvertBase(nbr, baseFrom, baseTo string) string {
	
	decimal := 0
	for i := 0; i < len(nbr); i++ {
		value := indexOf(nbr[i], baseFrom)
		decimal = decimal*len(baseFrom) + value
	}

	
	if decimal == 0 {
		return string(baseTo[0])
	}

	result := ""
	for decimal > 0 {
		remainder := decimal % len(baseTo)
		result = string(baseTo[remainder]) + result
		decimal /= len(baseTo)
	}

	return result
}


func indexOf(char byte, base string) int {
	for i := 0; i < len(base); i++ {
		if base[i] == char {
			return i
		}
	}
	return -1
}
	
func main() {
	result := ConvertBase("101011", "01", "0123456789")
	fmt.Println(result)
}