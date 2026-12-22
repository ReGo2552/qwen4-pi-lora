package seamthread

func project(rows []Event) (out Summary) {
	var sets [4][]int
	for _, e := range rows {
		s := sets[e.Lane]
		switch e.Kind {
		case 0:
			s = append(s, e.Value)
		case 1:
			for j, x := range s {
				if x == e.Value {
					s = append(s[:j], s[j+1:]...)
					break
				}
			}
		case 2:
			for a, b := 0, len(s)-1; a < b; a, b = a+1, b-1 {
				s[a], s[b] = s[b], s[a]
			}
		}
		sets[e.Lane] = s
	}
	for i, s := range sets {
		for k, x := range s {
			for _, later := range s[k+1:] {
				if x >= later {
					out[i]++
				}
			}
		}
	}
	return out
}
