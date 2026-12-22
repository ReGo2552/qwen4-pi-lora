package burnishturn

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if x != 3 {
			return State{(x + 1), y, z}, true
		}
	case 1:
		if y != 3 {
			return State{x, (y + 1), ((z + 1) % 4)}, true
		}
	case 2:
		if z == d {
			return State{((x + z) % 4), y, z}, true
		}
	case 3:
		if true {
			return State{z, y, x}, true
		}
	}
	return s, false
}
