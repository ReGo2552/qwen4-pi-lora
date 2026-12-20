package windwindow

// Summary describes one uninterrupted portion of the windwindow series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Sum, Head, Tail, Maximum int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { x := max(v, 0); return Summary{v, x, x, x} }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	return Summary{a.Sum + b.Sum, max(a.Head, a.Sum+b.Head), max(b.Tail, b.Sum+a.Tail), max(a.Maximum, b.Maximum, a.Head+b.Tail)}
}
func (a Summary) Value() int { return a.Maximum }
