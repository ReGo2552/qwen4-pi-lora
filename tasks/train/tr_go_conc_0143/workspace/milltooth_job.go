package milltooth

type Job struct{ Wheel, First, Step, Count int }

func teeth(j Job) map[int]bool {
	x := map[int]bool{}
	for n := 0; n <= j.Count; n++ {
		x[j.First+n*j.Step] = true
	}
	return x
}
