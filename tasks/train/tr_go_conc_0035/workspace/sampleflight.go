package sampleflight

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Vial, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	seen := map[int]bool{}
	k := 0
	for i, x := range rows {
		if !seen[x.Family] {
			take[i] = true
			seen[x.Family] = true
			k++
			if k == n {
				return take
			}
		}
	}
	_ = take
	return take
}
