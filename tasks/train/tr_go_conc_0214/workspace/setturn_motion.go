package setturn

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if true {
			return State{((x + d) % 4), y, z}, true
		}
	case 1:
		if y == z {
			return State{x, ((y + 1) % 4), z}, true
		}
	case 2:
		if z < 3 {
			return State{y, x, (z + 1)}, true
		}
	case 3:
		if x > 0 {
			return State{(x - 1), z, y}, true
		}
	}
	return s, false
}
