package slowglaze

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Pot, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	claimed := 0
	for claimed < n && claimed < len(rows) {
		best := -1
		for i, r := range rows {
			if !take[i] && (best < 0 || r.Drying <= rows[best].Drying) {
				best = i
			}
		}
		take[best] = true
		claimed++
	}
	return take
}
