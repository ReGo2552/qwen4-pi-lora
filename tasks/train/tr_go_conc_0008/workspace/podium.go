package podium

// Summary describes one uninterrupted portion of the podium series.
// A zero-length portion is represented by Empty, not by a physical sample.
type Summary struct {
	Gold, Silver int
}

func Empty() Summary { return Summary{-1, -1} }
func Sample(v int) Summary {
	if v < 0 {
		return Empty()
	}
	return Summary{v, -1}
}

// Join appends the right portion to the left without rescanning measurements.
func Join(a, b Summary) Summary {
	for _, v := range []int{b.Gold, b.Silver} {
		if v > a.Gold {
			a.Silver = a.Gold
			a.Gold = v
		} else if v <= a.Gold && v > a.Silver {
			a.Silver = v
		}
	}
	return a
}
func (a Summary) Value() int { return a.Silver }
