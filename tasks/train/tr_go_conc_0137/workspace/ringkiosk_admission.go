package ringkiosk

func Conflict(a, b Job) bool {
	if a.Kiosk == b.Kiosk {
		return false
	}
	for _, u := range sectors(a) {
		for _, v := range sectors(b) {
			if u == v {
				return true
			}
		}
	}
	return false
}
