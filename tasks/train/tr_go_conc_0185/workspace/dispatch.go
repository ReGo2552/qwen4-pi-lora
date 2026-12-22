package ribpallet

func (d *Desk) choose(step transform) []grant {
	busy := uint8(0)
	for i, it := range d.pending {
		m := uint8(1<<it.cmd.A | 1<<it.cmd.B)
		s, ok := step(d.levels, it.cmd)
		if busy&m == 0 && ok {
			return []grant{{i, s}}
		}
		busy = m
	}
	return nil
}
