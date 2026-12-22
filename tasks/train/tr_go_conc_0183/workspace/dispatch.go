package drumkey

func (d *Desk) choose(step transform) []grant {
	for offset := 1; offset <= 3; offset++ {
		lane := (d.lastLane + offset) % 3
		for i, it := range d.pending {
			if it.cmd.Lane != lane {
				continue
			}
			s, ok := step(d.levels, it.cmd)
			if ok {
				d.lastLane = (lane + 2) % 3
				return []grant{{i, s}}
			}
			break
		}
	}
	return nil
}
