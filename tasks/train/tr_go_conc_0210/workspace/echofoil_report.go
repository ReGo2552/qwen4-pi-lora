package echofoil

func project(rows []Event) (out Summary) {
	book := map[[2]int]int{}
	for _, e := range rows {
		k := [2]int{e.Writer, e.Lane}
		if e.Kind == 0 {
			book[k] = e.Value
		} else if v, ok := book[k]; ok && e.Kind == 1 {
			if e.Value == v {
				out[e.Lane]++
				delete(book, k)
			}
		}
	}
	return out
}
