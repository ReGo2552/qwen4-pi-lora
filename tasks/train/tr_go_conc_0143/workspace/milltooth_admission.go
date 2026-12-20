package milltooth

func Conflict(a, b Job) bool {
	if a.Wheel != b.Wheel {
		return false
	}
	x := teeth(a)
	for p := range teeth(b) {
		if !x[p] {
			return true
		}
	}
	return false
}
