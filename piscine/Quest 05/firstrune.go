package piscine

import ()

func FirstRune(s string) rune {

	letter := []rune(s) // change string to slice rune

	return letter[0] // return index 0
}

// func FirstRuneR(s string) rune { // same output but using for range

//  for _, r := range s {
// 	return r
//  }
// 	return 0
// }