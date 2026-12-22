package roundsign

func project(rows []Event) (out Summary) {
	var pos [8]int
	for _, e := range rows {
		i := e.Writer
		switch e.Kind {
		case 0:
			pos[i] = (pos[i] + e.Value) % 8
		case 1:
			pos[i] = (pos[i] + 16 - e.Value) % 8
		case 2:
			pos[i] = (8 - pos[i]) % 8
		case 3:
			out[pos[i]/2]++
		}
	}
	return out
}
