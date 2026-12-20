package dryrelease

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Ceramic, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	for i, r := range rows {
		if r.Due < n {
			take[i] = true
		}
	}
	return take
}
