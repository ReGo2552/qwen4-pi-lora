package loupeindex

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if x != 3 {
			return State{(x + 1), y, z}, true
		}
	case 1:
		if y != 3 {
			return State{x, (y + 1), z}, true
		}
	case 2:
		if true {
			return State{((z + d) % 4), y, x}, true
		}
	case 3:
		if z > 0 {
			return State{x, y, (z - 1)}, true
		}
	}
	return s, false
}
