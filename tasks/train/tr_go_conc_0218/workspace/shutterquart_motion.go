package shutterquart

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if (x + z) < 4 {
			return State{selectInt((x < 3), (x + 1), x), y, z}, true
		}
	case 1:
		if y < 3 {
			return State{z, (y + 1), x}, true
		}
	case 2:
		if true {
			return State{((x + 1) % 4), y, ((z + d) % 4)}, true
		}
	case 3:
		if z == y {
			return State{x, ((y + 3) % 4), z}, true
		}
	}
	return s, false
}
