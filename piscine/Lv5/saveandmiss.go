package piscine
import(

)
func SaveAndMiss(arg string, num int) string{

	if num <= 0 {
		return arg
	}
	
	result := ""

    for i := 0; i < len(arg); i += 2*num { // jump 2*mun after i:=0 and so on
        // keep first n characters
        end := i + num
        if end > len(arg) {
            end = len(arg)
        }
        result += arg[i:end]
    
    }
	return result
	
} 