package quarryaxis

func Conflict(a, b Job) bool {
	if a.Slab != b.Slab {
		return false
	}
	l, r := extent(a)
	x, y := extent(b)
	if a.Axis == b.Axis {
		return a.Line == b.Line && l <= y && x <= r
	}
	return l <= b.Line && b.Line < r && x <= a.Line && a.Line <= y
}
