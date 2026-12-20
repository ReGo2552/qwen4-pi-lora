package dryspan

// Summary describes one uninterrupted portion of the dryspan series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	N, Head, Tail, Best int
}

func Empty() Summary { return Summary{} }
func Sample(v int) Summary {
	if v > 0 {
		return Summary{1, 1, 1, 1}
	}
	return Summary{N: 1}
}

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	if a.N == 0 {
		return b
	}
	if b.N == 0 {
		return a
	}
	out := Summary{N: a.N + b.N, Head: a.Head, Tail: b.Tail, Best: max(a.Best, b.Best)}
	if a.Head == a.N {
		out.Head += b.Head
	}
	if b.Tail == b.N {
		out.Tail += a.Tail
	}
	return out
}
func (a Summary) Value() int { return a.Best }
