package orchardtransit

func Conflict(a, b Job) bool {
	return a.Orchard == b.Orchard && (same(a.Target, b.Source) || same(a.Target, b.Target))
}
