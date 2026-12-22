package frictiondial

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if true {
			return State{((x + 1) % 4), y, z}, true
		}
	case 1:
		if true {
			return State{x, (((y + x) + 1) % 4), z}, true
		}
	case 2:
		if z != x {
			return State{x, y, ((z + 1) % 4)}, true
		}
	case 3:
		if (x % 2) == (d % 2) {
			return State{(3 - x), z, y}, true
		}
	}
	return s, false
}
