package practise
import(

)

func WeAreUnique(str1 , str2 string) int {

	if str1 == "" && str2 == ""{
		return -1
	}

	count:= make(map[rune]int)
	seen1 := make(map[rune]bool)

	for _, ch:= range str1 {

		if !seen1[ch]{
			count[ch]++
			seen1[ch]= true
		}
	}
	seen2:= make(map[rune]bool)
	for _, ch:= range str2 {

		if !seen2[ch]{
			count[ch]++
			seen2[ch] =true
		}
	}
	res:= 0

	for _, v := range count{
		if v == 1 {
			res++
		}
	}
	return res

}