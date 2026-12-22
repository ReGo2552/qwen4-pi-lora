package duetalign

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if true {
			return State{(x / 2), y, z}, true
		}
	case 1:
		if true {
			return State{x, ((y + 1) % 4), z}, true
		}
	case 2:
		if z != d {
			return State{z, y, x}, true
		}
	case 3:
		if y > 0 {
			return State{x, (y - 1), (z / 2)}, true
		}
	}
	return s, false
}
