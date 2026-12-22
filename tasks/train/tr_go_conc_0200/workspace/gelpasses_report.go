package gelpasses

func project(rows []Event) (out Summary) {
	var mask [4]int
	for _, e := range rows {
		switch e.Kind {
		case 0:
			mask[e.Lane] |= e.Value
		case 1:
			mask[e.Lane] ^= e.Value
		case 2:
			for m := mask[e.Lane]; m > 0; m &= m - 1 {
				out[e.Lane]++
			}
		case 3:
			mask[e.Lane] = 0
		}
	}
	return out
}
