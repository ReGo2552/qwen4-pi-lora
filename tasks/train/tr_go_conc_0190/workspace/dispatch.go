package plankbender

func (d *Desk) choose(step transform) []grant {
	var counts [3]int
	var first [3]grant
	for i, it := range d.pending {
		s, ok := step(d.levels, it.cmd)
		if !ok {
			continue
		}
		k := it.cmd.Lane
		if counts[k] == 0 {
			first[k] = grant{i, s}
		}
		counts[k]++
	}
	best := 0
	for k := 1; k < 3; k++ {
		if counts[k] >= counts[best] {
			best = k
		}
	}
	if counts[best] == 0 {
		return nil
	}
	return []grant{first[best]}
}
