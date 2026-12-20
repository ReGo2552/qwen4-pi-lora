package postslot

func Conflict(a, b Job) bool {
	if a.Tray != b.Tray {
		return false
	}
	for _, u := range bins(a) {
		for _, v := range bins(b) {
			if u != v {
				return true
			}
		}
	}
	return false
}
