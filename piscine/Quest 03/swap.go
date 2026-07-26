package piscine
import()

func Swap(a *int, b *int) {


	*a , *b = *b , *a
}