package mirrortray

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Medal, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	if len(rows) <= 2*n {
		return take
	}
	for j := 0; j < n; j++ {
		take[j] = true
		take[len(rows)-1-j] = true
	}
	return take
}
