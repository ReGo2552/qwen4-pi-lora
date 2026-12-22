package sightturn

func project(rows []Event) (out Summary) {
	open := map[int]int{}
	for _, e := range rows {
		if e.Kind == 0 {
			open[e.Writer] = e.Lane
			continue
		}
		if start, ok := open[e.Writer]; ok && e.Kind == 1 {
			k := (start - e.Lane + 4) % 4
			out[k] += e.Value
			delete(open, e.Writer)
		}
	}
	return out
}
