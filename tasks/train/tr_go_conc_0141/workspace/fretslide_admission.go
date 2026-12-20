package fretslide

func Conflict(a, b Job) bool {
	return a.Neck == b.Neck && stringsCross(a.String, b.String) && (a.Press != 0 || b.Press != 0)
}
