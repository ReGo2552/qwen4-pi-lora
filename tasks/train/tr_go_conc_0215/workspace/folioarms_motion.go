package folioarms

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if (x < 3) && (y < 3) {
			return State{(x + 1), (y + 1), z}, true
		}
	case 1:
		if (x > 0) && (z < 3) {
			return State{(x - 1), y, (z + 1)}, true
		}
	case 2:
		if y > 0 {
			return State{x, (y - 1), ((z + d) % 4)}, true
		}
	case 3:
		if (z > 0) && (x != y) {
			return State{x, y, (z - 1)}, true
		}
	}
	return s, false
}
