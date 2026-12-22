package dyequota

func project(rows []Event) (out Summary) {
	var rem [4]int
	for _, e := range rows {
		i := e.Lane
		switch e.Kind {
		case 0:
			rem[i] = e.Value
		case 1:
			if rem[i] > e.Value {
				rem[i] -= e.Value
				out[i]++
			}
		case 2:
			rem[i] /= 2
		}
	}
	return out
}
