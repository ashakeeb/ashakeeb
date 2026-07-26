package piscine
import(
	//"strings"
)


func Join(strs []string, sep string) string {
res := ""

    for i, word := range strs {
        res += word
        if i != len(strs)-1 { // add space except after the last word
            res += sep
        }
    }

    return res
}

//  Using pre-defined func "strings"
// func Join(strs []string, sep string) string {

// 	slice:= strs[0:4]
// 	res:= strings.Join(slice, sep)

// 	return res

// }
