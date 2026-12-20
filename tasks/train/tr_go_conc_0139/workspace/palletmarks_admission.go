package palletmarks

func Conflict(a, b Job) bool {
	return a.Pallet == b.Pallet && (a.Layer == b.Layer) && cells(a.Mask)&cells(b.Mask) != 0
}
