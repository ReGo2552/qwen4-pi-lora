package brushbasin

func Conflict(a, b Job) bool {
	return shared(a.Brush, b.Brush) || (shared(a.Basin, b.Basin) && a.Dry == 0 && b.Dry == 0 && a.Solvent == b.Solvent)
}
