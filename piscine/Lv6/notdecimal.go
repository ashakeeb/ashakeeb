package piscine

import (
	// "math"
	"strconv"
)

func NotDecimal(dec string) string {
	if len(dec) == 0 {
		return "\n"
	}

	original := dec // save an original copy of string dec keep first code.. no error

	negative := false // check for minus '-' integer like "-19.525856"
	if dec[0] == '-' {
		negative = true
		dec = dec[1:] // new dec start from index 1....and so on
	}

	dotNum := 0    // numders of dots found
	dotIndex := -1 // dot no found use -1

	for i := 0; i < len(dec); i++ {
		if dec[i] == '.' {
			dotNum++
			dotIndex = i
		}
	}

	if dotNum > 1 || dotNum == 0 {
		return original + "\n"
	}

	intPart := dec[:dotIndex]
	decimal := dec[dotIndex+1:]

	allZeros := true

	for _, ch := range decimal {
		if ch != '0' {
			allZeros = false
		}
	}

	if allZeros { // decimal all zeros i.e. 1.000000

		return intPart + "\n"
	}

	num := 0

	for _, ch := range dec {
		if ch == '.' {
			continue
		}
		if ch < '0' || ch > '9' {
			return original + "\n"
		}

		num = num*10 + int(ch-'0')
	}

	str := strconv.Itoa(num)
	if negative {
		str = "-" + str
	}
	return str + "\n"
}
