package filmcontact

type Job struct{ Reel, A, B, Write int }

func bounds(j Job) (int, int) {
	if j.A > j.B {
		return j.A, j.A
	}
	return j.A, j.B
}
