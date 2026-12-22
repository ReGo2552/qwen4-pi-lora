package unisonboxes

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if true {
			return State{((x + 1) / 2), y, z}, true
		}
	case 1:
		if true {
			return State{x, (((x + y) + 1) % 4), z}, true
		}
	case 2:
		if z != d {
			return State{x, z, y}, true
		}
	case 3:
		if true {
			return State{y, x, (z / 2)}, true
		}
	}
	return s, false
}
