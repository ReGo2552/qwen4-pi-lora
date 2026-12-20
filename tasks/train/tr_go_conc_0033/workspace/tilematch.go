package tilematch

// selectBatch chooses positions in queue order; it never rearranges the backlog.
func selectBatch(rows []Tile, n int) []bool {
	take := make([]bool, len(rows))
	if n <= 0 || len(rows) == 0 {
		return take
	}
	for j := 1; j < len(rows); j++ {
		for k := 0; k < j; k++ {
			if rows[k].Width+rows[j].Width >= n {
				take[k] = true
				take[j] = true
				return take
			}
		}
	}
	return take
}
