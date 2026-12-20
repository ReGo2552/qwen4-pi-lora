package coolfall

// Summary describes one uninterrupted portion of the coolfall series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Count, Low, High, Loss int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { return Summary{Count: 1, Low: v, High: v} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	if a.Count == 0 {
		return b
	}
	if b.Count == 0 {
		return a
	}
	return Summary{a.Count + b.Count, min(a.Low, b.Low), max(a.High, b.High), max(a.Loss, b.Loss, b.High-a.Low)}
}
func (a Summary) Value() int { return a.Loss }
