package piscine

import (
	"strings"
)

func FifthAndSkip(str string) string {
	if len(str) == 0 {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Input\n"
	}
	builder := strings.Builder{}
	s := strings.ReplaceAll(str, " ", "")

	j := 0 /// counts char

	for _, ch := range s {
		if j == 5 {
			builder.WriteRune(rune(' '))
			j = 0
		} else {
			builder.WriteRune(rune(ch))
			j++

		}
	}

	return builder.String() + "\n"
}

// func main() {
// 	fmt.Print(piscine.FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
// 	fmt.Print(piscine.FifthAndSkip("This is a short sentence"))
// 	fmt.Print(piscine.FifthAndSkip("1234"))
// 	fmt.Print(piscine.FifthAndSkip("e 5$ @ 8* 7 =56 ;"))
// 	fmt.Print(piscine.FifthAndSkip("e 5£ @ 8* 7 =56 ;"))
// }
