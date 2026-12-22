package tubecollar

func (d *Desk) choose(step transform) []grant {
	for i, it := range d.pending {
		if i > 0 && d.bypassID == d.pending[0].id {
			return nil
		}
		s, ok := step(d.levels, it.cmd)
		if !ok {
			continue
		}
		if i > 0 {
			d.bypassID = it.id
		}
		return []grant{{i, s}}
	}
	return nil
}
