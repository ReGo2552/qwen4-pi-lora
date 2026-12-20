package tagbasket

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Piece, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	last := -1
	for i, r := range rows {
		if r.Label == n {
			last = i
			break
		}
	}
	if last < 0 {
		return take
	}
	for i := 0; i <= last; i++ {
		take[i] = true
	}
	return take
}
