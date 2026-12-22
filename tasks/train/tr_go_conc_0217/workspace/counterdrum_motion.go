package counterdrum

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if x < 3 {
			return State{(x + 1), y, z}, true
		}
	case 1:
		if x == 2 {
			return State{0, ((y + 1) % 4), z}, true
		}
	case 2:
		if y == d {
			return State{x, y, ((z + 1) % 4)}, true
		}
	case 3:
		if z > 0 {
			return State{x, ((y + 3) % 4), (z - 1)}, true
		}
	}
	return s, false
}
