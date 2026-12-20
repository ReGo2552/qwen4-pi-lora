package theatrecube

type Job struct{ Stage, Row, Seat, Sweep int }

func covers(x, y Job) bool { return x.Sweep == 1 && y.Sweep == 1 || x.Seat == y.Seat }
