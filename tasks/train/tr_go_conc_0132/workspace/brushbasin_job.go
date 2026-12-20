package brushbasin

type Job struct{ Brush, Basin, Solvent, Dry int }

func shared(x, y int) bool { return x == y }
