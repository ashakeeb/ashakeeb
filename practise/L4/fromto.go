package practise
import(
	"strconv"

)
func FromTo(from int, to int) string {

	if from < 0 || from > 99 || to < 0 || to > 99 {

		return "Invalid\n"
	}
	
	res:= ""

	if from <= to {

		for i:= from; i <= to; i++ {

			if i < 10 {

				res += "0" + strconv.Itoa(i)

			} else {
				res+= strconv.Itoa(i)
			}

			if i != to{

				res+= ", "
			}

		}
	} else {
		for i:= from; i >= to; i-- {
			
			if i < 10 {
				res += "0" + strconv.Itoa(i)

			}else {
				res += strconv.Itoa(i)
			}

			if i != to {
				res += ", "
			}
		}
	}
	return res + "\n"

}