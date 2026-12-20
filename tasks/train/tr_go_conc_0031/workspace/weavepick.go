package weavepick

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Strip, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	seen := map[int]bool{}
	used := 0
	for i, r := range rows {
		if !seen[r.Dye] && used < n {
			take[i] = true
			seen[i] = true
			used++
		}
	}
	return take
}
