package canalturn

func Conflict(a, b Job) bool {
	if a.Canal != b.Canal {
		return false
	}
	l, r, u := path(a)
	x, y, v := path(b)
	return l < r && x < y && l < y && x < r && (u != v || (a.Wide != 0 && b.Wide != 0))
}
