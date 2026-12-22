package bevelreturn

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if true {
			return State{((x + 1) % 4), ((y + 2) % 4), z}, true
		}
	case 1:
		if z < 3 {
			return State{y, x, (z + 1)}, true
		}
	case 2:
		if x == d {
			return State{x, ((y + 3) % 4), z}, true
		}
	case 3:
		if z > 0 {
			return State{((x + 3) % 4), y, (z - 1)}, true
		}
	}
	return s, false
}
