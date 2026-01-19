// Empty filepackage piscine
package piscine
func LastRune(s string) rune {
	arr := []rune(s)
	last := len(arr) - 1

	return arr[last]
}
