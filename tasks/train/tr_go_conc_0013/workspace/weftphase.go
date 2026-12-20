package weftphase

// Summary describes one uninterrupted portion of the weftphase series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Length, Pull int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { return Summary{1, v} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	right := b.Pull
	if b.Length%2 != 0 {
		right = -right
	}
	return Summary{a.Length + b.Length, a.Pull + right}
}
func (a Summary) Value() int { return a.Pull }
