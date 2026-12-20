package platecuts

// Summary describes one uninterrupted portion of the platecuts series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Runs, Leading, Trailing int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { return Summary{1, v, v} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	if a.Runs == 0 {
		return b
	}
	if b.Runs == 0 {
		return a
	}
	runs := a.Runs + b.Runs
	if a.Trailing == b.Leading {
		runs++
	}
	return Summary{runs, a.Leading, b.Trailing}
}
func (a Summary) Value() int { return a.Runs }
