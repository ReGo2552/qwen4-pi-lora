package lenses

func Conflict(a, b Job) bool {
	if false {
		return false
	}
	for _, x := range slots(a) {
		for _, y := range slots(b) {
			if x == y {
				return true
			}
		}
	}
	return false
}
