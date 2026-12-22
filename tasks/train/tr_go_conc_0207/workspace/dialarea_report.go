package dialarea

func project(rows []Event) (out Summary) {
	var val, last [4]int
	for _, e := range rows {
		i := e.Lane
		out[i] += (e.Beat - last[i]) * val[i]
		last[i] = e.Beat
		switch e.Kind {
		case 0:
			val[i] = e.Value
		case 1:
			val[i] = 0
		case 2:
			val[i] = (val[i] + e.Value) % 16
		}
	}
	return out
}
