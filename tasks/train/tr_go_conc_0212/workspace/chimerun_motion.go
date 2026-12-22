package chimerun

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if x < 3 {
			return State{(x + 1), y, z}, true
		}
	case 1:
		if x < 3 {
			return State{(x + 1), (((y + z) + d) % 4), z}, true
		}
	case 2:
		if (y < 3) && (x > 0) {
			return State{(x - 1), (y + 1), z}, true
		}
	case 3:
		if true {
			return State{z, x, ((y + d) % 4)}, true
		}
	}
	return s, false
}
