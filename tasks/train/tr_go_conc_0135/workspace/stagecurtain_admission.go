package stagecurtain

func Conflict(a, b Job) bool {
	if a.Stage != b.Stage || a.Mode == 0 && b.Mode == 0 {
		return false
	}
	return hits(a.Left, b.Left) || hits(a.Right, b.Right) || hits(a.Left, b.Right)
}
