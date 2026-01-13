package piscine

func UltimateDivMod(a *int, b *int) {
	callA := *a
	*a = callA / *b
	*b = callA % *b
}
