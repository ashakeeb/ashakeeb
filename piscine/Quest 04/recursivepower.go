package piscine

import(

)

func RecursivePower(nb int, power int) int {

if power < 0 {
	return 0
}

if power == 0 { // edge case no 0 power
		return 1
	}
result :=1
  
result = nb * RecursivePower(nb, power -1)

return result

}