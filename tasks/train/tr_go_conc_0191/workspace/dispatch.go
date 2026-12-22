package lacestop

func (d *Desk) choose(step transform) []grant {
	for i, it := range d.pending {
		s, ok := step(d.levels, it.cmd)
		if !ok {
			continue
		}
		for j := i + 1; j < len(d.pending); j++ {
			q := d.pending[j].cmd
			if _, already := step(d.levels, q); !already {
				continue
			}
			t, ok := step(s, q)
			if ok {
				return []grant{{i, s}, {j, t}}
			}
		}
	}
	return nil
}
