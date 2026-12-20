package splicestop

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Cut, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	for i, r := range rows {
		if r.Mark == n {
			for j := 0; j < i; j++ {
				take[j] = true
			}
			return take
		}
	}
	return take
}
