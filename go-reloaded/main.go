package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	file, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	output := Process(string(file))

	err = os.WriteFile(os.Args[2], []byte(output+"\n"), 0o644) // Write the output to the specified file
	// 0o644 is the file permission (read and write for owner, read for group and others)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
}
func Process(str string) string {
	res := ""
	inQuote := false
	for i := 0; i < len(str); i++ {

		start, end := FindPreviousWord(res) // used in all command checks
		cmd, skip := command(str, i)        // skip inter i

		if skip > 0 { // stop panic

			// (cap, 6)
			// Capitalize first letter of 6 previous word
			if cmd == "cap" && skip == 8 {
				words := int(str[i+6] - '0')
				res = capitalized(res, words)

			}
			// (cap)
			// Capitalize first letter of previous word
			if cmd == "cap" && skip == 5 {
				// Remove spaces before the word
				for len(res) > 0 && res[len(res)-1] == ' ' {
					res = res[:len(res)-1]
				}
				if start < len(res) &&
					res[start] >= 'a' &&
					res[start] <= 'z' {

					res = res[:start] + string(res[start]-32) + res[start+1:]

				}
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
			// capitalize 2 whole word from audit
			if cmd == "up" && skip == 7 {
				words := int(str[i+5] - '0')
				res = uppercaseWords(res, words)
			}

			// (low, 3)
			// Lowercase first letter of 3 previous word
			if cmd == "low" && skip == 8 {
				words := int(str[i+6] - '0')
				res = lowercase(res, words)

			}
			// (hex)
			// Hexadecimal to decimal
			if cmd == "hex" && skip == 5 {
				hexWord := res[start : end+1]
				decimal := HexToDecimal(hexWord)

				res = res[:start] + strconv.Itoa(decimal)
			}

			// (bin)
			// Decimal to binary
			if cmd == "bin" && skip == 5 {
				binWord := res[start : end+1] // end+1 == 16 ->> len(a)-1 +1 = 15 position
				decimal := BinaryToDecimal(binWord)

				res = res[:start] + strconv.Itoa(decimal)
			}

			// skip command
			i += skip - 1
			continue
		}
		//Changing a to an and handling punctuations and single quotation ''
		word := res[start : end+1]

		if i < len(str) { // stop out of range
			switch str[i] {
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
				res = removeTrailingSpaces(res)

				res += string(str[i])

				if i+1 < len(str) &&
					str[i+1] != ' ' &&
					str[i+1] != '.' &&
					str[i+1] != ',' &&
					str[i+1] != '!' &&
					str[i+1] != '?' &&
					str[i+1] != ':' &&
					str[i+1] != ';' {

					res += " "
				}
				continue

			case '\'': // single quotation handling

				if !inQuote {
					// Opening quote

					res += "'"

					// Skip spaces after the opening quote
					for i+1 < len(str) && str[i+1] == ' ' {
						i++
					}

					inQuote = true

				} else {
					// Closing quote

					// Remove spaces before the closing quote
					res = removeTrailingSpaces(res)

					res += "'"
					inQuote = false
				}

				continue
			}

		}

		res += string(str[i])

	}

	return removeTrailingSpaces(res)
}

func capitalized(s string, count int) string {
	end := len(s) - 1

	for count > 0 && end >= 0 {

		// skip spaces
		for end >= 0 && s[end] == ' ' {
			end-- //move backward to find the last char
		}

		// find start of word
		start := end
		for start >= 0 && s[start] != ' ' {
			start-- //move backward to find the space before the word
		}
		start++ // move from that space to the first char

		// capitalize first letter
		if s[start] >= 'a' && s[start] <= 'z' {
			s = s[:start] + string(s[start]-32) + s[start+1:]
		}

		// move before this word
		end = start - 1

		count--
	}

	return s
}

func lowercase(str string, count int) string {
	// Remove spaces at the end
	for len(str) > 0 && str[len(str)-1] == ' ' {
		str = str[:len(str)-1]
	}

	end := len(str) - 1

	for count > 0 && end >= 0 {

		// skip spaces
		for end >= 0 && str[end] == ' ' {
			end--
		}

		// find start of word
		start := end
		for start >= 0 && str[start] != ' ' {
			start--
		}
		start++

		// lowercase whole word
		for j := start; j <= end; j++ {
			if str[j] >= 'A' && str[j] <= 'Z' {
				str = str[:j] + string(str[j]+32) + str[j+1:]
			}
		}

		// move before this word
		end = start - 1

		count--
	}

	return str
}
func HexToDecimal(hex string) int {
	num := 0
	for _, ch := range hex {
		num *= 16
		if ch >= '0' && ch <= '9' {
			num += int(ch - '0')
		} else if ch >= 'A' && ch <= 'F' {
			num += int(ch-'A') + 10
		} else if ch >= 'a' && ch <= 'f' {
			num += int(ch-'a') + 10
		}
	}
	return num

}
func command(s string, i int) (string, int) {
	// (cap)
	if i+4 < len(s) && // i offset at 0 so --> 0 1 2 3 4 = (cap)
		s[i] == '(' && // i == skip
		s[i+1] == 'c' &&
		s[i+2] == 'a' &&
		s[i+3] == 'p' &&
		s[i+4] == ')' {
		return "cap", 5
	}

	// (cap, 6)
	if i+7 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'c' &&
		s[i+2] == 'a' &&
		s[i+3] == 'p' &&
		s[i+4] == ',' &&
		s[i+5] == ' ' &&
		s[i+6] >= '1' &&
		s[i+6] <= '9' &&
		s[i+7] == ')' {
		return "cap", 8
	}

	// (up)
	if i+3 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'u' &&
		s[i+2] == 'p' &&
		s[i+3] == ')' {
		return "up", 4
	}

	// (up, 2)
	if i+6 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'u' &&
		s[i+2] == 'p' &&
		s[i+3] == ',' &&
		s[i+4] == ' ' &&
		s[i+5] >= '1' &&
		s[i+5] <= '9' &&
		s[i+6] == ')' {
		return "up", 7
	}
	// (low, 3)
	if i+7 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'l' &&
		s[i+2] == 'o' &&
		s[i+3] == 'w' &&
		s[i+4] == ',' &&
		s[i+5] == ' ' &&
		s[i+6] >= '1' &&
		s[i+6] <= '9' &&
		s[i+7] == ')' {
		return "low", 8
	}

	// (hex)
	if i+4 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'h' &&
		s[i+2] == 'e' &&
		s[i+3] == 'x' &&
		s[i+4] == ')' {
		return "hex", 5
	}

	// (bin)
	if i+4 < len(s) &&
		s[i] == '(' &&
		s[i+1] == 'b' &&
		s[i+2] == 'i' &&
		s[i+3] == 'n' &&
		s[i+4] == ')' {
		return "bin", 5
	}

	return "", 0
}
func FindPreviousWord(str string) (int, int) {
	end := len(str) - 1

	// skip spaces before command (do not delete them)
	for end >= 0 && str[end] == ' ' {
		end--
	}

	// find start of previous word
	start := end
	for start >= 0 && str[start] != ' ' {
		start--
	}
	start++

	return start, end
}
func BinaryToDecimal(bin string) int {
	num := 0

	for _, ch := range bin {
		num *= 2

		if ch == '1' {
			num++
		}
	}

	return num
}
func uppercaseWords(str string, count int) string {

	end := len(str) - 1

	for count > 0 && end >= 0 {

		// Skip spaces at the end
		for end >= 0 && str[end] == ' ' {
			end--
		}

		// Find start of word
		start := end
		for start >= 0 && str[start] != ' ' {
			start--
		}
		start++

		// Uppercase the whole word
		for i := start; i <= end; i++ {
			if str[i] >= 'a' && str[i] <= 'z' {
				str = str[:i] + string(str[i]-32) + str[i+1:]
			}
		}

		// Move before this word
		end = start - 1

		count--
	}

	return str
}
func removeTrailingSpaces(str string) string {
	for len(str) > 0 && str[len(str)-1] == ' ' {
		str = str[:len(str)-1]
	}
	return str
}
