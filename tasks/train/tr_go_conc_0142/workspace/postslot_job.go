package postslot

type Job struct{ Tray, Bin, Overflow, Carry int }

func bins(j Job) []int {
	var x []int
	if j.Bin > 0 {
		x = append(x, j.Bin)
	}
	if j.Overflow > 0 {
		x = append(x, j.Overflow)
	}
	return x
}
