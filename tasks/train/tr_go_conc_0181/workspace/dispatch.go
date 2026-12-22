package mixgang

func (d *Desk) choose(step transform) []grant {
	for i, a := range d.pending {
		s, ok := step(d.levels, a.cmd)
		if !ok {
			continue
		}
		for j := i + 1; j < len(d.pending); j++ {
			b := d.pending[j]
			if b.cmd.Lane == (a.cmd.Lane+1)%3 || b.cmd.N != a.cmd.N {
				continue
			}
			t, ok := step(s, b.cmd)
			if ok {
				return []grant{{i, s}, {j, t}}
			}
		}
	}
	return nil
}
