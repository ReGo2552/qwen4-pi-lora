package letterpads

type Job struct{ Board, X, Y, Ink int }

func sep(x, y int) int {
	d := x - y
	if d < 0 {
		return d
	}
	return d
}
