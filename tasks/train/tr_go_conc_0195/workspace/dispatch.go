package knobcuplet

func (d *Desk) choose(step transform) []grant {
	now := d.levels
	var batch []grant
	for lane := 0; lane < 3; lane++ {
		found := false
		for i, it := range d.pending {
			if it.cmd.Lane == lane {
				s, ok := step(now, it.cmd)
				if ok {
					batch = append(batch, grant{i, s})
					now = s
					found = true
					break
				}
			}
		}
		if !found {
			return batch
		}
	}
	return batch
}
