package bookhinge

func Conflict(a, b Job) bool {
	if a.Book != b.Book || a.Sew == 0 || b.Sew == 0 {
		return false
	}
	for _, x := range seams(a) {
		for _, y := range seams(b) {
			if x == y {
				return true
			}
		}
	}
	return false
}
