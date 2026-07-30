package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	output := Process(string(data))

	err = os.WriteFile(os.Args[2], []byte(output+"\n"), 0o644)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}
}

// Helper functions
func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}

	var result string

	for i, ch := range s {
		if i == 0 && ch >= 'a' && ch <= 'z' { // capitalize first letter
			result += string(ch - 32)
		} else {
			result += string(ch)
		}
	}

	return result
}

func isPunctuation(s string) bool {
	return s == "." ||
		s == "," ||
		s == "!" ||
		s == "?" ||
		s == ":" ||
		s == ";"
}

func tokenize(text string) []string { // split text into tokens (words, punctuation, commands)
	var tokens []string
	current := ""

	for i := 0; i < len(text); i++ {
		c := text[i]

		// command (hex, bin, cap, up, low)
		if c == '(' {
			if current != "" {
				tokens = append(tokens, current) // add current word (it) token before command
				current = ""
			}

			cmd := ""
			for i < len(text) {
				cmd += string(text[i]) // build command token

				if text[i] == ')' { // end of command
					break
				}
				i++
			}

			tokens = append(tokens, cmd) // add command as a token ex. "(cap, 3)"
			continue                     // continue to next character after processing command.
			// This ensures that the command is treated as a single token and not split into multiple tokens.
			// For example, without this continue, "(cap, 3)" might be split into "(", "cap", ",", "3", ")" which would break the intended functionality.

		}

		// punctuation
		if strings.ContainsRune(".,!?;:", rune(c)) {
			if current != "" {
				tokens = append(tokens, current) // add current token before punctuation
				current = ""
			}

			tokens = append(tokens, string(c)) // add punctuation as a token
			continue
		}
		if c == '"' { // double quote
			if current != "" {
				tokens = append(tokens, current)
				current = ""
			}

			tokens = append(tokens, "\"") // add double quote as a token
			continue
		}

		if c == '\n' { // newline
			if current != "" {
				tokens = append(tokens, current) // add current token before newline
				current = ""

			}

			tokens = append(tokens, "\n") // add newline as a token
			continue
		}
		if c == '\'' { // single quote
			if current != "" {
				tokens = append(tokens, current)
				current = ""
			}

			tokens = append(tokens, "'")
			continue
		}

		if c == ' ' || c == '\t' { // space or tab
			if current != "" {
				tokens = append(tokens, current)
				current = ""
			}
			continue
		}

		current += string(c) // build current token (word)
	}

	if current != "" { // add last token if exists ex. "test" at the end of "this is a test."
		tokens = append(tokens, current)
	}

	return tokens // return list of tokens ex. ["Hello", ",", "world", "!", "\n", "(cap)", "this", "is", "a", "test", "."]
}

func Process(text string) string {
	words := tokenize(string(text)) //

	var result []string

	for i := 0; i < len(words); i++ {
		word := words[i] // current token

		switch word {

		case "(cap)":
			if len(result) > 0 {
				result[len(result)-1] = // modify last word in result
				capitalize(result[len(result)-1]) // capitalize last word
			}

			continue

		case "(up)":
			if len(result) > 0 {
				result[len(result)-1] = strings.ToUpper(result[len(result)-1]) // uppercase last word
			}
			continue

		case "(low)":
			if len(result) > 0 {
				result[len(result)-1] = strings.ToLower(result[len(result)-1]) // lowercase last word
			}
			continue

		case "(hex)":
			if len(result) > 0 {
				n, err := strconv.ParseInt(result[len(result)-1], 16, 64) // parse as hex
				if err == nil {
					result[len(result)-1] = strconv.FormatInt(n, 10) // convert to decimal string
				}
			}
			continue

		case "(bin)":
			if len(result) > 0 {
				n, err := strconv.ParseInt(result[len(result)-1], 2, 64) // parse as binary
				if err == nil {
					result[len(result)-1] = strconv.FormatInt(n, 10) // convert to decimal string
				}
			}
			continue
		}

		if strings.HasPrefix(word, "(cap, ") { // e.g. (cap, 3)
			numStr := strings.TrimSuffix( // remove prefix and suffix to get the number
				strings.TrimPrefix(word, "(cap, "), // remove "(cap, "
				")",
			)

			n, err := strconv.Atoi(numStr) // convert number string to int
			if err == nil {
				start := len(result) - n // calculate starting index
				if start < 0 {           // if start is negative, set to 0 to avoid out of range
					start = 0
				}

				for j := start; j < len(result); j++ { // range from start to end of result
					result[j] = capitalize(result[j]) // capitalize each word in the range
				}
			}
			continue
		}

		if strings.HasPrefix(word, "(up, ") {
			numStr := strings.TrimSuffix(
				strings.TrimPrefix(word, "(up, "),
				")",
			)

			n, err := strconv.Atoi(numStr)
			if err == nil {
				start := len(result) - n
				if start < 0 {
					start = 0
				}

				for j := start; j < len(result); j++ {
					result[j] = strings.ToUpper(result[j])
				}
			}
			continue
		}

		if strings.HasPrefix(word, "(low, ") {
			numStr := strings.TrimSuffix(
				strings.TrimPrefix(word, "(low, "),
				")",
			)

			n, err := strconv.Atoi(numStr)
			if err == nil {
				start := len(result) - n
				if start < 0 {
					start = 0
				}

				for j := start; j < len(result); j++ {
					result[j] = strings.ToLower(result[j])
				}
			}
			continue
		}

		result = append(result, word) // add current word to result (after processing commands)
	}

	for i := 0; i < len(result)-1; i++ { // check for "a" followed by a word starting with a vowel

		if strings.ToLower(result[i]) == "a" && len(result[i+1]) > 0 { // current word is "a" and next word is not empty

			first := strings.ToLower(string(result[i+1][0])) // inspect first letter of next word and convert to lowercase for comparison

			if first == "a" || // if first letter is a vowel
				first == "e" ||
				first == "i" ||
				first == "o" ||
				first == "u" {

				if result[i] == "A" {
					result[i] = "An"
				} else {
					result[i] = "an"
				}
			}
		}
	}

	inQuote := false
	output := ""

	for i, token := range result {

		if token == "'" { // toggle inQuote state
			if !inQuote {
				// opening quote
				if i > 0 && result[i-1] != "\n" { // add space before opening quote if previous token is not a newline
					output += " "
				}
				output += "'" // add opening quote
				inQuote = true
			} else {
				// closing quote
				output += "'"
				inQuote = false // add closing quote
			}
			continue
		}

		if token == `"` { // double quote, toggle inQuote state
			output += token
			continue
		}
		if i > 0 &&
			result[i-1] != "\n" && // previous token is not a newline
			result[i-1] != "'" && // previous token is not a single quote
			result[i-1] != `"` && // previous token is not a double quote
			!isPunctuation(token) { // current token is not punctuation
			output += " " // add space before token
		}

		output += token // add current token
	}

	return output
}
