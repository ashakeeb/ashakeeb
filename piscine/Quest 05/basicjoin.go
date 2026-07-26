package piscine
import( //"strings"


)
func BasicJoin(elems []string) string {
res := ""

    for i, word := range elems {
        res += word
        if i != len(elems)-1 { // add space except after the last word
            res += ""
        }
    }

    return res
}





//  Using pre-defined func "strings"
// func BasicJoin(elems []string) string {

// 	slice := elems[0:4]
// 	res := strings.Join(slice, "")
	

// 	return res


// }