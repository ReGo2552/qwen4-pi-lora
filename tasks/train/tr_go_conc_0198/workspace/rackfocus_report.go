package rackfocus

func project(rows []Event) (out Summary) {
	start := map[[2]int]int{}
	for _, e := range rows {
		id := [2]int{e.Writer, e.Lane}
		if e.Kind == 0 {
			start[id] = e.Value
		} else if a, ok := start[id]; e.Kind == 1 && ok {
			out[e.Lane] += abs(e.Value - a)
			start[id] = e.Value
		}
	}
	return out
}
