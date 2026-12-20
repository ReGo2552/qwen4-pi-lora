package indexcomb

func Conflict(a, b Job) bool {
	return a.File == b.File && (a.Modify != 0 || b.Modify != 0) && (begins(a, b))
}
