package rollprefix

// Summary describes one uninterrupted portion of the rollprefix series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Length, Ready int
}

func Empty() Summary { return Summary{} }
func Sample(v int) Summary {
	if v < 0 {
		return Summary{1, 0}
	}
	return Summary{1, 1}
}

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	n := a.Ready
	if b.Ready == b.Length {
		n += b.Ready
	}
	return Summary{a.Length + b.Length, n}
}
func (a Summary) Value() int { return a.Ready }
