package piscine
import()

func StrRev(s string) string {


result:= ""
for i := len(s)-1; i >= 0; i-- { // for unicode like arabic not ok
		result += string(s[i])
	}
return result
}