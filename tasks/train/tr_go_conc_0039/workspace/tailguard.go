package tailguard

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Entry, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	edge := max(0, len(rows)-n-1)
	for i := 0; i < edge; i++ {
		take[i] = true
	}
	return take
}
