package overdubspan

func project(rows []Event) (out Summary) {
	live := map[[2]int]bool{}
	last := 0
	for _, e := range rows {
		if n := len(live); n > 0 {
			out[min(4, n)-1] += e.Beat - last
		}
		key := [2]int{0, e.Lane}
		if e.Kind == 0 {
			live[key] = true
		} else if e.Kind == 1 {
			delete(live, key)
		}
		last = e.Beat
	}
	return out
}
