package theatrecube

func Conflict(a, b Job) bool { return a.Stage == b.Stage && covers(a, b) }
