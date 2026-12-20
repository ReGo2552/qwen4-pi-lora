package combroll

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Coil, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	k := 0
	for i, r := range rows {
		if r.Gauge == rows[0].Gauge && i < n {
			take[i] = true
			k++
		}
	}
	return take
}
