package piscine
import(
  "fmt")
  func Split(s, sep string) []string {
	var result []string
	start := 0

	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}

	result = append(result, s[start:])
	return result
}

func main() {
    s := "HelloHAhowHAareHAyou?"
    fmt.Printf("%#v\n", Split(s, "HA"))
}
  