package yarnhank

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Length, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	for i, r := range rows {
		if i > n || r.Shade != rows[0].Shade {
			break
		}
		take[i] = true
	}
	return take
}
