package piscine



func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}
	var Res []int

	for i := min; i < max; i++ {
		Res = append(Res, i)
	}
	return Res
}
