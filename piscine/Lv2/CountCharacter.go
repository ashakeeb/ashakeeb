package piscine

import (
	
)
func CountChar(str string, c rune) int {

    count :=0

    if str == "" {

        return 0
    }

    for _, ch := range str { // for...range used for rune 
		if ch == c {
			count++
		}
        
    }
    return count
}


	
	


