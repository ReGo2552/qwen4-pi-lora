package floatroom

// Summary describes one uninterrupted portion of the floatroom series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Delta, Floor int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { return Summary{v, min(0, v)} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	return Summary{a.Delta + b.Delta, min(a.Floor, b.Floor)}
}
func (a Summary) Value() int { return -a.Floor }
