package rubslide

func project(rows []Event) (out Summary) {
	type strip struct{ w, v int }
	var bins [4][]strip
	for _, e := range rows {
		x := bins[e.Lane]
		switch e.Kind {
		case 0:
			x = append(x, strip{e.Writer, e.Value})
		case 1:
			keep := x[:0]
			for _, q := range x {
				if q.w != e.Writer {
					keep = append(keep, q)
				}
			}
			x = keep
		case 2:
			if len(x) > 0 {
				x = x[:len(x)-1]
			}
		}
		bins[e.Lane] = x
	}
	for l, s := range bins {
		for _, q := range s {
			out[l] += q.v
		}
	}
	return out
}
