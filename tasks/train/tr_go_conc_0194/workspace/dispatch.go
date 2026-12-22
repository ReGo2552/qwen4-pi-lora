package restrail

func (d *Desk) choose(step transform) []grant {
	latest := map[int]grant{}
	for i, it := range d.pending {
		s, ok := step(d.levels, it.cmd)
		if ok {
			latest[it.cmd.Lane] = grant{i, s}
		}
	}
	best := -1
	var keep grant
	for _, g := range latest {
		if best < 0 || g.index > best {
			best = g.index
			keep = g
		}
	}
	if best < 0 {
		return nil
	}
	return []grant{keep}
}
