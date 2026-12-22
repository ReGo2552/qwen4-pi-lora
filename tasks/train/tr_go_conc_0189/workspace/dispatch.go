package ribcurl

func (d *Desk) choose(step transform) []grant {
	best, score := -1, 0
	var frame Levels
	for i, it := range d.pending {
		s, ok := step(d.levels, it.cmd)
		if !ok {
			continue
		}
		cost := 0
		for k, x := range s {
			cost += abs(x - d.levels[k])
		}
		if best < 0 || cost > score {
			best, score, frame = i, cost, s
		}
	}
	if best < 0 {
		return nil
	}
	return []grant{{best, frame}}
}
