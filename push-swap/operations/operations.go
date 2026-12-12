package operations

func Sa(stackA []int) {
	if len(stackA) < 2 {
		return
	}
	stackA[0], stackA[1] = stackA[1], stackA[0]
}

func Sb(stackB []int) {
	if len(stackB) < 2 {
		return
	}

	stackB[0], stackB[1] = stackB[1], stackB[0]
}
func Ss(stackA, stackB []int) {
	Sa(stackA)
	Sb(stackB)
}
func Pa(stackA, stackB *[]int) {
	if len(*stackB) == 0 {
		return
	}

	value := (*stackB)[0]
	*stackB = (*stackB)[1:]
	*stackA = append([]int{value}, *stackA...)
}
func Pb(stackA, stackB *[]int) {
	if len(*stackA) == 0 {
		return
	}

	value := (*stackA)[0]
	*stackA = (*stackA)[1:]
	*stackB = append([]int{value}, *stackB...)
}
func Ra(stackA *[]int) {
	if len(*stackA) < 2 {
		return
	}

	first := (*stackA)[0]
	*stackA = append((*stackA)[1:], first)
}
func Rb(stackB *[]int) {
	if len(*stackB) < 2 {
		return
	}

	first := (*stackB)[0]
	*stackB = append((*stackB)[1:], first)
}
func Rr(stackA, stackB *[]int) {
	Ra(stackA)
	Rb(stackB)
}
func Rra(stackA *[]int) {
	if len(*stackA) < 2 {
		return
	}

	last := (*stackA)[len(*stackA)-1]
	*stackA = append([]int{last}, (*stackA)[:len(*stackA)-1]...)
}
func Rrb(stackB *[]int) {
	if len(*stackB) < 2 {
		return
	}

	last := (*stackB)[len(*stackB)-1]
	*stackB = append([]int{last}, (*stackB)[:len(*stackB)-1]...)
}
func Rrr(stackA, stackB *[]int) {
	Rra(stackA)
	Rrb(stackB)
}
