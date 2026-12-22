package collarstyles

func project(rows []Event) (out Summary) {
	stack := map[int][]int{}
	for _, e := range rows {
		v := stack[e.Writer]
		switch e.Kind {
		case 0:
			v = append(v, e.Lane)
		case 1:
			if len(v) > 0 {
				v = v[:len(v)-1]
			}
		case 2:
			j := e.Lane
			if len(v) > 0 {
				j = v[0]
			}
			out[j] += e.Value
		}
		stack[e.Writer] = v
	}
	return out
}
