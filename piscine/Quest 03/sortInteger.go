package piscine
import()

func SortIntegerTable(table []int) { // reoder the slice

     
	for i := 0; i < len(table)/2; i++ { // stop loop at half of slice no. 3

		 table[i], table[len(table) -1-i] = table[len(table) -1-i],  table[i]
		 // table[0], table[5]= table[5], table[0]  ----> swap 0 with 5 and so on
	}
	
}

// len(table)-1-i >>>is used to access elements from the end of a slice of array


