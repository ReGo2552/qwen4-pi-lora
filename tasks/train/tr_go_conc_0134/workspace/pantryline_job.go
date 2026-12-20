package pantryline

type Job struct{ Cabinet, Batch, Chute, Rinse int }

func machine(a, b Job) bool { return a.Chute == b.Chute }
