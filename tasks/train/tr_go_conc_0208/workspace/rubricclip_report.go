package rubricclip

func project(rows []Event) (out Summary) {
	var masks [8]int
	for _, e := range rows {
		switch e.Kind {
		case 0:
			masks[e.Writer] |= 1 << e.Lane
		case 1:
			masks[e.Writer] ^= 1 << e.Lane
		case 2:
			for i := 0; i < 4; i++ {
				if masks[e.Writer]&(1<<i) != 0 {
					out[i] += e.Value
				}
			}
		}
	}
	return out
}
