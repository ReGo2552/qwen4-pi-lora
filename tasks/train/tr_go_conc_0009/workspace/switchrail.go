package switchrail

// Summary describes one uninterrupted portion of the switchrail series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Mask int
}

func Empty() Summary { return Summary{} }
func Sample(v int) Summary {
	if v < 0 || v >= 4 {
		return Summary{}
	}
	return Summary{1 << v}
}

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	return Summary{a.Mask | b.Mask}
}
func (a Summary) Value() int { return a.Mask }
