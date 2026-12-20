package main

func swap(x [2]string, flip bool) [2]string {
	if flip {
		return [2]string{x[1], x[0]}
	}
	return x
}
func impose(pages []string, n, sig int, in Input) []Sheet {
	at := func(j int) string {
		if j >= len(pages) {
			return "_"
		}
		return pages[j]
	}
	sheets := []Sheet{}
	for j := 0; j < n/4; j++ {
		left, right := n-1-2*j, 2*j
		front := [2]string{at(left), at(right)}
		back := [2]string{at(right + 1), at(left - 1)}
		sheets = append(sheets, Sheet{sig, j, swap(front, in.RightBinding), swap(back, in.Tumble)})
	}
	return sheets
}
func Solve(in Input) (Output, error) {
	caps, e := choices(in.Sizes)
	if e != nil {
		return nil, e
	}
	groups, e := sections(in)
	if e != nil {
		return nil, e
	}
	out := []Sheet{}
	sig := 0
	for _, g := range groups {
		selected, e := plan(len(g), caps)
		if e != nil {
			return nil, e
		}
		for _, n := range selected {
			take := n
			if take > len(g) {
				take = len(g)
			}
			out = append(out, impose(g[:take], n, sig, in)...)
			sig++
			g = g[take:]
		}
	}
	return out, nil
}
