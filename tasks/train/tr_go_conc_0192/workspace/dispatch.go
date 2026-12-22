package apertureturn

func (d *Desk) choose(step transform) []grant {
	var batch []grant
	now := d.levels
	for lane := 0; lane < 3; lane++ {
		for i, it := range d.pending {
			if it.cmd.Lane != lane {
				continue
			}
			s, ok := step(d.levels, it.cmd)
			_ = now
			if ok {
				batch = append(batch, grant{i, s})
				now = s
				break
			}
		}
	}
	return batch
}
