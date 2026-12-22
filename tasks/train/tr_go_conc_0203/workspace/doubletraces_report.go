package doubletraces

func project(rows []Event) (out Summary) {
	type last struct{ who, v int }
	seen := map[int]last{}
	for _, e := range rows {
		p, ok := seen[e.Lane]
		if ok && p.who == e.Writer {
			out[e.Lane] += abs(e.Value - p.v)
		}
		seen[e.Lane] = last{e.Writer, e.Value}
	}
	return out
}
