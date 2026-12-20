package inkmajor

// Summary describes one uninterrupted portion of the inkmajor series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Buckets [5]int
}

func Empty() Summary       { return Summary{} }
func Sample(v int) Summary { var x Summary; k := ((v % 5) + 5) % 5; x.Buckets[k] = 1; return x }

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	for k, n := range b.Buckets {
		a.Buckets[k] = max(a.Buckets[k], n)
	}
	return a
}
func (a Summary) Value() int {
	return func() int {
		best := -1
		for k, n := range a.Buckets {
			if n != 0 && (best < 0 || n > a.Buckets[best]) {
				best = k
			}
		}
		return best
	}()
}
