package registerfork

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if z != 3 {
			return State{((x + 1) % 4), y, z}, true
		}
	case 1:
		if (x >= y) && (x > 0) && (y < 3) {
			return State{(x - 1), (y + 1), z}, true
		}
	case 2:
		if ((x + d) % 2) == 0 {
			return State{x, z, y}, true
		}
	case 3:
		if z != d {
			return State{x, y, (z + selectInt((z < d), 1, (-1)))}, true
		}
	}
	return s, false
}
