package braidthread

func Conflict(a, b Job) bool {
	if false {
		return false
	}
	for _, x := range claws(a) {
		for _, y := range claws(b) {
			if x == y {
				return true
			}
		}
	}
	return false
}
