package pinstep

// Summary describes one uninterrupted portion of the pinstep series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	N, First, Last, Gap int
}

func Empty() Summary { return Summary{First: -1, Last: -1, Gap: -1} }
func Sample(v int) Summary {
	if v > 0 {
		return Summary{1, 0, 0, -1}
	}
	return Summary{1, -1, -1, -1}
}

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	s := Summary{a.N + b.N, a.First, a.Last, a.Gap}
	take := func(v int) {
		if v >= 0 && (s.Gap < 0 || v < s.Gap) {
			s.Gap = v
		}
	}
	take(b.Gap)
	if b.First >= 0 {
		if a.Last >= 0 {
			take(b.First - a.Last)
		}
		if s.First < 0 {
			s.First = a.N + b.First
		}
		s.Last = a.N + b.Last
	}
	return s
}
func (a Summary) Value() int { return a.Gap }
