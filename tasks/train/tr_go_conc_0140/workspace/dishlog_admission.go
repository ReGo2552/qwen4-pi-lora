package dishlog

func Conflict(a, b Job) bool {
	if a.Dish != b.Dish || a.Lane != b.Lane {
		return false
	}
	d := a.Tick - b.Tick
	if d < 0 {
		d = -d
	}
	x, y := reach(a), reach(b)
	if y < x {
		x = y
	}
	return d <= x
}
