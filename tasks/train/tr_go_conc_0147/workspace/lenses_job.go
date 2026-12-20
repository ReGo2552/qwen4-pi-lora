package lenses

type Job struct{ Rack, Column, Flip int }

func slots(j Job) []int {
	x := (j.Column%8 + 8) % 8
	if j.Flip != 0 {
		return []int{x, 8 - x}
	}
	return []int{x}
}
