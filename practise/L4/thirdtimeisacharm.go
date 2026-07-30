package practise

func ThirdTimeIsACharm(str string) string {
	if str == "" {
		return "\n"
	}

	res := ""

	for i := 2; i < len(str); i += 3 {
		res += string(str[i])
	}

	return res + "\n"
}
