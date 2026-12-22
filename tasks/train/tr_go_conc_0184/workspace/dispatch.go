package knitpacket

func (d *Desk) choose(step transform) []grant {
	now := d.levels
	var batch []grant
	for i, it := range d.pending {
		s, ok := step(now, it.cmd)
		if !ok {
			return batch
		}
		now = s
		batch = append(batch, grant{i, s})
		if it.cmd.Seal {
			return batch
		}
	}
	return nil
}
