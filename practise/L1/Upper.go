package practise

import (
	//"fmt"
	"strconv"
)

func Upper(a string) string {
	res := ""

	for i := 0; i < len(a); i++ {

		cmd, skip := command(a, i)

		if skip > 0 {

			// (cap, 6)
			// Capitalize first letter of 6 previous word
			if cmd == "cap" && skip == 8 {
				words := int(a[i+6] - '0')
				res = capitalized(res, words)

			} else {
				// (cap)
				// Capitalize first letter of previous word
				for len(res) > 0 && res[len(res)-1] == ' ' {
					res = res[:len(res)-1]
				}
				start, _ := findPreviousWord(res) // no need end

				if start < len(res) &&
					res[start] >= 'a' &&
					res[start] <= 'z' {

					res = res[:start] + string(res[start]-32) + res[start+1:]
				}
				// (up)
				// capitalize whole word
				if cmd == "up" && skip == 4 {
					for j := start; j < len(res) && res[j] != ' '; j++ {
						if res[j] >= 'a' && res[j] <= 'z' {
							res = res[:j] + string(res[j]-32) + res[j+1:]
						}
					}
				}

			}
			// (low, 3)
			// Lowercase first letter of previous word
			if cmd == "low" && skip == 8 {
				words := int(a[i+6] - '0')
				res = lowercase(res, words)

			}
			// (hex)
			// Hexadecimal to Decimal
			if cmd == "hex" && skip == 5 {

				start, end := findPreviousWord(res) //needs end

				hexWord := res[start : end+1]
				decimal := HexToDecimal(hexWord)

				res = res[:start] + strconv.Itoa(decimal)
			}

			if cmd == "bin" && skip == 5 {

				start, end := findPreviousWord(res)

				binWord := res[start : end+1]// end+1 == 16 ->> len(a)-1 +1 = 15
				decimal := BinaryToDecimal(binWord)

				res = res[:start] + strconv.Itoa(decimal)
			}
			// skip command
			i += skip - 1
			continue
		}

		res += string(a[i])
	}

	return res
}

func capitalized(res string, count int) string {
	end := len(res) - 1

	for count > 0 && end >= 0 {

		// skip spaces
		for end >= 0 && res[end] == ' ' {
			end--
		}

		// find start of word
		start := end
		for start >= 0 && res[start] != ' ' {
			start--
		}
		start++

		// capitalize first letter
		if res[start] >= 'a' && res[start] <= 'z' {
			res = res[:start] + string(res[start]-32) + res[start+1:]
		}

		// move before this word
		end = start - 1

		count--
	}

	return res
}

func lowercase(res string, count int) string {
	end := len(res) - 1

	for count > 0 && end >= 0 {

		// skip spaces
		for end >= 0 && res[end] == ' ' {
			end--
		}

		// find start of word
		start := end
		for start >= 0 && res[start] != ' ' {
			start--
		}
		start++

		// lowercase whole word
		for j := start; j <= end; j++ {
			if res[j] >= 'A' && res[j] <= 'Z' {
				res = res[:j] + string(res[j]+32) + res[j+1:]
			}
		}

		// move before this word
		end = start - 1

		count--
	}

	return res
}

func HexToDecimal(hex string) int {
	res := 0
	for _, ch := range hex {
		res *= 16
		if ch >= '0' && ch <= '9' {
			res += int(ch - '0')
		} else if ch >= 'A' && ch <= 'F' {
			res += int(ch-'A') + 10
		} else if ch >= 'a' && ch <= 'f' {
			res += int(ch-'a') + 10
		}
	}
	return res

}

func command(a string, i int) (string, int) {
	// (cap)
	if i+4 < len(a) && // i offset at 0 so --> 0 1 2 3 4 = (cap)
		a[i] == '(' &&
		a[i+1] == 'c' &&
		a[i+2] == 'a' &&
		a[i+3] == 'p' &&
		a[i+4] == ')' {
		return "cap", 5
	}

	// (cap, 6)
	if i+7 < len(a) &&
		a[i] == '(' &&
		a[i+1] == 'c' &&
		a[i+2] == 'a' &&
		a[i+3] == 'p' &&
		a[i+4] == ',' &&
		a[i+5] == ' ' &&
		a[i+6] >= '1' &&
		a[i+6] <= '9' &&
		a[i+7] == ')' {
		return "cap", 8
	}

	// (up)
	if i+3 < len(a) &&
		a[i] == '(' &&
		a[i+1] == 'u' &&
		a[i+2] == 'p' &&
		a[i+3] == ')' {
		return "up", 4
	}
	// (low, 3)
	if i+7 < len(a) &&
		a[i] == '(' &&
		a[i+1] == 'l' &&
		a[i+2] == 'o' &&
		a[i+3] == 'w' &&
		a[i+4] == ',' &&
		a[i+5] == ' ' &&
		a[i+6] >= '1' &&
		a[i+6] <= '9' &&
		a[i+7] == ')' {
		return "low", 8
	}

	// (hex)
	if i+4 < len(a) &&
		a[i] == '(' &&
		a[i+1] == 'h' &&
		a[i+2] == 'e' &&
		a[i+3] == 'x' &&
		a[i+4] == ')' {
		return "hex", 5
	}

	// (hex)
	if i+4 < len(a) &&
		a[i] == '(' &&
		a[i+1] == 'b' &&
		a[i+2] == 'i' &&
		a[i+3] == 'n' &&
		a[i+4] == ')' {
		return "bin", 5
	}

	return "", 0
}
func findPreviousWord(res string) (int, int) {
	end := len(res) - 1

	// skip spaces before command (do not delete them)
	for end >= 0 && res[end] == ' ' {
		end--
	}

	// find start of previous word
	start := end
	for start >= 0 && res[start] != ' ' {
		start--
	}
	start++

	return start, end
}
func BinaryToDecimal(bin string) int {
	res := 0

	for _, ch := range bin {
		res *= 2

		if ch == '1' {
			res++
		}
	}

	return res
}
