package loadslip

func (d *Desk) choose(step transform) []grant {
	for i, it := range d.pending {
		s, ok := step(d.levels, it.cmd)
		if !ok {
			continue
		}
		q := it.cmd
		batch := []grant{{i, s}}
		for j := i + 1; j < len(d.pending); j++ {
			z := d.pending[j].cmd
			if z.A == q.A && z.B == q.B && z.N == q.N && z.Seal == q.Seal && z.Lane == q.Lane {
				batch = append(batch, grant{j, s})
			}
		}
		return batch
	}
	return nil
}
