package tapwicket

func project(rows []Event) (out Summary) {
	type tap struct{ until, by int }
	live := map[int]tap{}
	for _, e := range rows {
		if e.Kind == 0 {
			live[e.Lane] = tap{e.Beat + e.Value, e.Writer}
		} else if m, ok := live[e.Lane]; e.Kind == 1 && ok && m.by != e.Writer && e.Beat <= m.until {
			out[e.Lane]++
			delete(live, e.Lane)
		}
	}
	return out
}
