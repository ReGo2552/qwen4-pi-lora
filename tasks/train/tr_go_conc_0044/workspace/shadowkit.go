package shadowkit

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Pigment, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	seen := map[int]int{}
	for j, r := range rows {
		if k, ok := seen[r.Shade]; ok && j-k > n {
			take[k] = true
			take[j] = true
			return take
		}
		if _, ok := seen[r.Shade]; !ok {
			seen[r.Shade] = j
		}
	}
	return take
}
