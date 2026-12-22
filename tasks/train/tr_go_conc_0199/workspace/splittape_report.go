package splittape

func project(rows []Event) (out Summary) {
	type seen struct{ lane, t int }
	active := map[int]seen{}
	for _, e := range rows {
		if e.Lane == 0 {
			active[e.Writer] = seen{0, e.Beat}
			continue
		}
		a, ok := active[e.Writer]
		if !ok || a.lane >= e.Lane {
			continue
		}
		out[e.Lane] = max(out[e.Lane], e.Beat-a.t)
		active[e.Writer] = seen{e.Lane, e.Beat}
		if e.Lane == 3 {
			out[0]++
			delete(active, e.Writer)
		}
	}
	return out
}
