package filmshoe

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if (x < 3) && (z != d) {
			return State{(x + 1), y, z}, true
		}
	case 1:
		if y > 0 {
			return State{x, (y - 1), ((z + 1) % 4)}, true
		}
	case 2:
		if x != y {
			return State{y, x, z}, true
		}
	case 3:
		if z < 3 {
			return State{x, ((x + z) % 4), (z + 1)}, true
		}
	}
	return s, false
}
