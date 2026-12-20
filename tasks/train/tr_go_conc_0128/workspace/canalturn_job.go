package canalturn

type Job struct{ Canal, From, To, Wide int }

func path(j Job) (int, int, int) {
	if j.To < j.From {
		return j.To, j.From, 1
	}
	return j.From, j.To, 1
}
