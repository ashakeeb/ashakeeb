package practise
import()

func SaveAndMiss(arg string, num int) string {

	if num <= 0 {
		return arg
	}

	res:= ""

	for i:=0; i <len(arg); i+=2 * num {

		end := i + num

		if end > len(arg){
			end = len(arg)
		}

		res+= string(arg[i:end])
	}

	return res

}