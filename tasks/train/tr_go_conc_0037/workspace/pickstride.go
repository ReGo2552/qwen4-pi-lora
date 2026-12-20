package pickstride

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Bead, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	for i := range rows {
		if i%n == 0 {
			take[i] = true
		}
	}
	return take
}
