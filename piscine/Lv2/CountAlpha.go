package piscine

import (
	
)
func CountAlpha (s string) int {
	
count :=0
for _, ch := range s {
		if  (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') { 
			count++
		}
	}
	return count
}


