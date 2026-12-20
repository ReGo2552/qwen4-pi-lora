package direction

// Summary describes one uninterrupted portion of the direction series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	First, Last, Turns int
}

func Empty() Summary { return Summary{} }
func Sample(v int) Summary {
	s := 0
	if v < 0 {
		s = -1
	} else if v > 0 {
		s = 1
	}
	return Summary{First: s, Last: s}
}

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	if a.First == 0 {
		return b
	}
	if b.First == 0 {
		return a
	}
	changes := a.Turns + b.Turns
	if a.First != b.Last {
		changes++
	}
	return Summary{a.First, b.Last, changes}
}
func (a Summary) Value() int { return a.Turns }
