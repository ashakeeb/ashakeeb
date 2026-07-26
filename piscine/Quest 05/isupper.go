package piscine
import(

)

func IsUpper(s string) bool {
    
	for _, r := range s{
		
		if r <= 'A' || r >= 'Z' { // outside capital letters
			return false
		}
		
	}
	return true
}

