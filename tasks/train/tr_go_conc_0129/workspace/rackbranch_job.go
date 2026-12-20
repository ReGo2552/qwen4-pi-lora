package rackbranch

type Job struct{ Rack, Bin, Shelf, Wash int }

func overlap(a, b Job) bool {
	if a.Bin == 0 || b.Bin == 0 {
		return a.Shelf == b.Shelf
	}
	return a.Bin == b.Bin && (a.Shelf == 0 || b.Shelf == 0 || a.Shelf == b.Shelf)
}
