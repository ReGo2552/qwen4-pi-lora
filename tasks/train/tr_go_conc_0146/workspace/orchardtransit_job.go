package orchardtransit

type Job struct{ Orchard, Source, Target int }

func same(x, y int) bool { return x == y }
