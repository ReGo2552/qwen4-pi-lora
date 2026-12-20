package quarryaxis

type Job struct{ Slab, Axis, Line, From, To int }

func extent(j Job) (int, int) {
	l, r := j.From, j.To
	if l > r {
		l = r
	}
	return l, r
}
