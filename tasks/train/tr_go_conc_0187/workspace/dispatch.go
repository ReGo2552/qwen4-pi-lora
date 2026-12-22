package lanternprism

func (d *Desk) choose(step transform) []grant {
	for i, it := range d.pending {
		a, ok := step(d.levels, it.cmd)
		if !ok {
			continue
		}
		for j := i + 1; j < len(d.pending); j++ {
			q := d.pending[j].cmd
			b, ok := step(d.levels, q)
			if !ok {
				continue
			}
			ab, x := step(a, q)
			ba, y := step(b, it.cmd)
			if x && y && ab == ba {
				return []grant{{i, a}, {j, ab}}
			}
		}
		return []grant{{i, a}}
	}
	return nil
}
