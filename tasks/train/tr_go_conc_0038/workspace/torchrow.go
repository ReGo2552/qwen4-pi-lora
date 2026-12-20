package torchrow

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Blank, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	for i, r := range rows {
		if i >= n {
			break
		}
		if i > 0 && r.Band == rows[i-1].Band {
			break
		}
		take[i] = true
	}
	return take
}
