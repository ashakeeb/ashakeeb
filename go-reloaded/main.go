package reloaded

import (
	//"fmt"
	//"os"
	"strconv"
)

// func main() {
// 	if len(os.Args) != 3 {
// 		fmt.Println("Usage: go run . input.txt output.txt")
// 		return
// 	}

// 	file, err := os.ReadFile(os.Args[1])
// 	if err != nil {
// 		fmt.Println("Error reading file:", err)
// 		return
// 	}

// 	output := Process(string(file))

// 	err = os.WriteFile(os.Args[2], []byte(output+"\n"), 0o644)
// 	if err != nil {
// 		fmt.Println("Error writing file:", err)
// 	}
// }

func Process(a string) string {
	res := ""
	inQuote := false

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
				// (up, 2)
				if cmd == "up" && skip == 7 {
					words := int(a[i+5] - '0')
					res = uppercaseWords(res, words)
				}

			}
			// (low, 3)
			// Lowercase first letter of previous word
			if cmd == "low" && skip == 8 {
				words := int(a[i+6] - '0')
				res = lowercase(res, words)

			}
			// (hex)
			// Hexadecimal to decimal
			if cmd == "hex" && skip == 5 {

				start, end := findPreviousWord(res) //needs end

				hexWord := res[start : end+1]
				decimal := HexToDecimal(hexWord)

				res = res[:start] + strconv.Itoa(decimal)
			}

			// (bin)
			// Decimal to binary
			if cmd == "bin" && skip == 5 {

				start, end := findPreviousWord(res)

				binWord := res[start : end+1] // end+1 == 16 ->> len(a)-1 +1 = 15 position
				decimal := BinaryToDecimal(binWord)

				res = res[:start] + strconv.Itoa(decimal)
			}

			// skip command
			i += skip - 1
			continue
		}
		//Changing a to an and handling punctuations and single quotation ''
		start, end := findPreviousWord(res)
		word := res[start : end+1]

		if i < len(a) { // stop out of range
			switch a[i] {
			case 'a', 'e', 'i', 'o', 'u',
				'A', 'E', 'I', 'O', 'U':

				switch word {
				case "a":
					res = res[:start] + "an" + res[end+1:]
				case "A":
					res = res[:start] + "An" + res[end+1:]
				}

			case '.', ',', '!', '?', ':', ';':
				// Remove spaces before punctuation
				for len(res) > 0 && res[len(res)-1] == ' ' {
					res = res[:len(res)-1]
				}

				res += string(a[i])

				if i+1 < len(a) &&
					a[i+1] != ' ' &&
					a[i+1] != '.' &&
					a[i+1] != ',' &&
					a[i+1] != '!' &&
					a[i+1] != '?' &&
					a[i+1] != ':' &&
					a[i+1] != ';' {

					res += " "
				}
				continue

			case '\'': // single quotation
				if !inQuote {
					// Opening quote

					res += "'"

					// Skip spaces after the opening quote
					for i+1 < len(a) && a[i+1] == ' ' {
						i++
					}

					inQuote = true

				} else {
					// Closing quote

					// Remove spaces before the closing quote
					for len(res) > 0 && res[len(res)-1] == ' ' {
						res = res[:len(res)-1]
					}

					res += "'"
					inQuote = false
				}

				continue
			}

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

	// (up, 2)
	if i+7 < len(a) &&
		a[i] == '(' &&
		a[i+1] == 'u' &&
		a[i+2] == 'p' &&
		a[i+3] == ',' &&
		a[i+4] == ' ' &&
		a[i+5] >= '1' &&
		a[i+5] <= '9' &&
		a[i+6] == ')' {
		return "up", 7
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

	// (bin)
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
func uppercaseWords(res string, count int) string {
	end := len(res) - 1

	for count > 0 && end >= 0 {

		// Skip spaces at the end
		for end >= 0 && res[end] == ' ' {
			end--
		}

		// Find start of word
		start := end
		for start >= 0 && res[start] != ' ' {
			start--
		}
		start++

		// Uppercase the whole word
		for i := start; i <= end; i++ {
			if res[i] >= 'a' && res[i] <= 'z' {
				res = res[:i] + string(res[i]-32) + res[i+1:]
			}
		}

		// Move before this word
		end = start - 1

		count--
	}

	return res
}
