package stagecurtain

type Job struct{ Stage, Left, Right, Mode int }

func hits(x, y int) bool { return x == y }
