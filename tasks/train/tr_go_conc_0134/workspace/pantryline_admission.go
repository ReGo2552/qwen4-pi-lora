package pantryline

func Conflict(a, b Job) bool {
	return a.Cabinet == b.Cabinet && (machine(a, b) || a.Batch == b.Batch && (a.Rinse != 0 || b.Rinse != 0))
}
