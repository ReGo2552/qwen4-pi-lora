package stairclips

func (d *Desk) choose(step transform) []grant {
	latest := map[int]int{}
	for i, it := range d.pending {
		if _, ok := latest[it.cmd.A]; !ok {
			latest[it.cmd.A] = i
		}
	}
	for i, it := range d.pending {
		if latest[it.cmd.A] != i {
			continue
		}
		s, ok := step(d.levels, it.cmd)
		if ok {
			return []grant{{i, s}}
		}
	}
	return nil
}
