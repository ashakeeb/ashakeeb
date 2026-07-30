package piscine

func Slice(a []string, nbrs ...int) []string {
	if len(nbrs) == 0 {
		return a
	}

	from := nbrs[0]

	if from < 0 {
		from = len(a) + from
	}
	if from < 0 || from > len(a) {
		return a
	}
	if len(nbrs) == 1 {
		return a[from:]
	}
	to := nbrs[1]

	if to < 0 {
		to = len(a) + to
	}
	if to < 0 || to > len(a) {
		return a
	}
	if to < from {
		return []string(nil)
	}
	return a[from:to]
}

// Slice(a)				Returns the whole slice.
// Slice(a, start)		Returns a[start:], handling negative indexes.
// Slice(a, start, end)	Returns a[start:end], handling negative indexes
// 						and returning nil if start > end.
