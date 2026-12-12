package main

import (
	"os"
	"strings"
)

func GenerateASCII(text, style string) (string, error) {

	// Select banner
	var file string

	switch style {
	case "shadow":
		file = "banners/shadow.txt"

	case "thinkertoy":
		file = "banners/thinkertoy.txt"

	case "standard":
		file = "banners/standard.txt"

	default:
		file = "banners/standard.txt"
	}

	// Read banner
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}

	font := strings.Split(string(data), "\n")

	var rows [8]string
	var result strings.Builder

	for i := 0; i < len(text); i++ {

		// Handle \n
		if text[i] == '\\' && i+1 < len(text) && text[i+1] == 'n' {
			addRows(&result, rows)
			rows = [8]string{}
			i++
			continue
		}

		c := text[i]

		if c < ' ' || c > '~' {
			continue
		}

		start := (int(c)-32)*9 + 1

		for line := 0; line < 8; line++ {
			rows[line] += font[start+line]
		}
	}

	if rows[0] != "" {
		addRows(&result, rows)
	}

	return result.String(), nil
}

func addRows(result *strings.Builder, rows [8]string) {
	for i := 0; i < 8; i++ {
		result.WriteString(rows[i])
		result.WriteString("\n")
	}
}
