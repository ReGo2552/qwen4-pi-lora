package peakminute

// Summary describes one uninterrupted portion of the peakminute series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	N, Peak, Index int
}

func Empty() Summary       { return Summary{Index: -1} }
func Sample(v int) Summary { return Summary{1, v, 0} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	if a.N == 0 {
		return b
	}
	if b.N == 0 {
		return a
	}
	s := Summary{a.N + b.N, a.Peak, a.Index}
	if b.Peak >= a.Peak {
		s.Peak = b.Peak
		s.Index = a.N + b.Index
	}
	return s
}
func (a Summary) Value() int { return a.Index }
