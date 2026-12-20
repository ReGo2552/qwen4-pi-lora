package glazewheel

func Conflict(a, b Job) bool {
	return a.Wheel == b.Wheel && (a.Spray != 0 || b.Spray != 0) && distance(a.Slot, b.Slot) < a.Reach+b.Reach
}
