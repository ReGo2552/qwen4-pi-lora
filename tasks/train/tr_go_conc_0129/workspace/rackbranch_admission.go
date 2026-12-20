package rackbranch

func Conflict(a, b Job) bool {
	return a.Rack == b.Rack && overlap(a, b) && (a.Wash != 0 && b.Wash != 0)
}
