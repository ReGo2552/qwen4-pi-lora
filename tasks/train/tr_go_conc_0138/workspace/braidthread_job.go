package braidthread

type Job struct{ Loom, Strand, Fork int }

func claws(j Job) []int {
	if j.Strand <= 0 {
		return nil
	}
	r := []int{j.Strand}
	if j.Fork == 1 {
		r = append(r, 2*j.Strand, 2*j.Strand-1)
	}
	return r
}
