package chargeboat

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Crate, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	left := n
	for i, r := range rows {
		if r.Mass >= left {
			break
		}
		take[i] = true
		left -= r.Mass
	}
	return take
}
