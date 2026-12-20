package filmcontact

func Conflict(a, b Job) bool {
	if a.Reel != b.Reel || (a.Write == 0 && b.Write == 0) {
		return false
	}
	l, r := bounds(a)
	x, y := bounds(b)
	return l < r && x < y && l < y && x <= r
}
