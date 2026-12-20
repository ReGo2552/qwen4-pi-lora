package beadload

// Summary describes one uninterrupted portion of the beadload series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Count, Weight, Moment int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { return Summary{1, v, v} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	return Summary{a.Count + b.Count, a.Weight + b.Weight, a.Moment + b.Moment + a.Count*b.Count}
}
func (a Summary) Value() int { return a.Moment }
