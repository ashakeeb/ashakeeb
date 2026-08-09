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

	err = os.WriteFile(os.Args[2], []byte(output+"\n"), 0o644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
}

func Process(str string) string {
	res := ""

	for i := 0; i < len(str); i++ {

		start, end := FindPreviousWord(res)
		cmd, skip := command(str, i)

		if skip > 0 {
			if cmd == "cap" && skip == 8 {
				words := int(str[i+6] - '0')
				res = capitalized(res, words)

			}

			if cmd == "cap" && skip == 5 {
				for len(res) > 0 && res[len(res)-1] == ' ' {
					res = res[:len(res)-1]
					if start < len(res) &&
						res[start] >= 'a' &&
						res[start] <= 'z' {
						res = res[:start] + string(res[start]-32) + res[start+1:]
					}
				}
			}
			if cmd == "up" && skip == 4 {
				for j := start; j < len(res) && res[j] != ' '; j++ {
					if res[j] >= 'a' && res[j] <= 'z' {
						res = res[:j] + string(res[j]-32) + res[j+1:]
					}
				}
			}
			if cmd == "up" && skip == 7 {
				words := int(str[i+5] - '0')
				res = uppercaseWords(res, words)

			}
			if cmd == "low" && skip == 8 {
				words := int(str[i+6] - '0')
				res = lowercase(res, words)
			}
			if cmd == "hex" && skip == 5 {
				hexWord := res[start : end+1] // part of slice res[6:10] == 42 hex
				decimanl := HexToDeci(hexWord)
				res = res[:start] + strconv.Itoa(decimanl) 
			}
			if cmd == "bin" && skip == 5 {
				binWord := res[start : end+1]
				decimal := BintoDec(binWord)
				res = res[:start] + strconv.Itoa(decimal) 
			}
			i += skip - 1
			continue
		}

		word := res[start: end+1]

		if i < len(str) {
			switch str[i] {
				case 'a', 'e', 'i', 'o', 'u',
					 'A', 'E', 'I', 'O', 'U' :

					 switch word {
					 	case "a" :
							res =res[:start] + "an" + res[end+1:] // word before "a" and word after it

						case "A" :
							res =res[:start] + "An" + res[end+1:]
					 }

				case '.', ',', '!', '?', ':', ';':

					res = removeTrailingSpaces(res)

					res+= string(str[i])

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

				case '\'' :
					inQuote:= false
					if !inQuote{

						res+= "'"

						for i+1 <len(str) && str[i+1] == ' '{
							i++
						}
						inQuote = true
					}else {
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
		res += string(str[i])
	}
	return res
}

// Helper functions
func FindPreviousWord(str string) (int, int) {
	end := len(str) - 1

	for end >= 0 && str[end] == ' ' {
		end--
	}
	start := end
	for start >= 0 && str[start] != ' ' {
		start--
	}
	start++
	return start, end
}
func command(s string, i int) (string, int) {
	//(cap)
	if i+4 < len(s) &&
		s[i] == '(' &&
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
func capitalized(s string, count int) string {
	end := len(s) - 1
	for count > 0 && end >= 0 {

		//skip spaces
		for end >= 0 && s[end] == ' ' {
			end--
		}

		// find start of word
		start := end
		for start >= 0 && s[start] != ' ' {
			start--
		}
		start++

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
func uppercaseWords(s string, count int) string {

	end := len(s) - 1

	for count > 0 && end >= 0 {

		for end >= 0 && s[end] == ' ' {
			end--
		}
		start := end
		for start >= 0 && s[start] != ' ' {
			start--
		}
		start++
		for i := start; i <= end; i++ {
			if s[i] >= 'a' && s[i] <= 'z' {
				s = s[:i] + string(s[i]-32) + s[i+1:]
			}
		}
		end = start - 1
		count--
	}
	return s

}
func lowercase(s string, count int) string {
	end := len(s) - 1

	for count > 0 && end >= 0 {
		for end >= 0 && s[end] == ' ' {
			end--
		}
		start := end
		for start >= 0 && s[start] != ' ' {
			start--
		}
		start++
		for j := start; j <= end; j++ {
			if s[j] >= 'A' && s[j] <= 'Z' {
				s = s[:j] + string(s[j]+32) + s[j+1:]
			}
		}
		end = start - 1
		count--
	}
	return s
}
func HexToDeci(hex string) int {
	num := 0

	for _, ch := range hex {

		num = num * 16

		if ch >= '0' && ch <= '9' {
			num += int(ch) - '0'

		} else if ch >= 'A' && ch <= 'F' {
			num += int(ch-'A') + 10

		} else if ch >= 'a' && ch <= 'f' {
			num += int(ch-'a') + 10
		}
	}

	return num

}
func BintoDec(bin string) int {
	num := 0

	for _, ch := range bin {
		num *= 2

		if ch == '1' {
			num++
		}
	}

	return num
}
func removeTrailingSpaces(str string) string {
	for len(str) > 0 && str[len(str)-1] == ' ' {
		str = str[:len(str)-1]
	}
	return str
}