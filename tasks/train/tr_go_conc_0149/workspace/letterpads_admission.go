package letterpads

func Conflict(a, b Job) bool {
	if a.Board != b.Board {
		return false
	}
	d := sep(a.X, b.X) + sep(a.Y, b.Y)
	return d == 0 || (d <= 2 && (a.Ink != 0 || b.Ink != 0))
}
