package ripplecane

func (d *Desk) choose(step transform) []grant {
	start, end := -1, -1
	for i, it := range d.pending {
		if it.cmd.Seal {
			start, end = -1, i
		}
	}
	for i := start + 1; i <= end; i++ {
		s, ok := step(d.levels, d.pending[i].cmd)
		if ok {
			return []grant{{i, s}}
		}
	}
	return nil
}
