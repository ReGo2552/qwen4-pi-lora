package reticlecost

func advance(s State, op, d int) (State, bool) {
	x, y, z := s.X, s.Y, s.Z
	switch op {
	case 0:
		if x != y {
			return State{y, x, z}, true
		}
	case 1:
		if y < 3 {
			return State{x, (y + 1), z}, true
		}
	case 2:
		if true {
			return State{((x + 1) % 4), ((z + d) % 4), ((z + 1) % 4)}, true
		}
	case 3:
		if z > 0 {
			return State{((y + z) % 4), x, (z - 1)}, true
		}
	}
	return s, false
}
