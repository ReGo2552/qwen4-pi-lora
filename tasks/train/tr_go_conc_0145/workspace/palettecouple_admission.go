package palettecouple

func Conflict(a, b Job) bool {
	if a.Bench != b.Bench || a.Flash == 0 || b.Flash == 0 {
		return false
	}
	for _, p := range channels(a.Lamp) {
		for _, q := range channels(b.Lamp) {
			if p == q {
				return true
			}
		}
	}
	return false
}
