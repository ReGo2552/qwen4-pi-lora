package slopepaths

// Summary describes one uninterrupted portion of the slopepaths series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	N, First, Last, Head, Tail, Paths int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { return Summary{1, v, v, 1, 1, 1} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	if a.N == 0 {
		return b
	}
	if b.N == 0 {
		return a
	}
	s := Summary{a.N + b.N, a.First, b.Last, a.Head, b.Tail, a.Paths + b.Paths}
	if a.Last < b.First {
		s.Paths += min(a.Tail, b.Head)
		if a.Head == a.N {
			s.Head += b.Head
		}
		if b.Tail == b.N {
			s.Tail += a.Tail
		}
	}
	return s
}
func (a Summary) Value() int { return a.Paths }
