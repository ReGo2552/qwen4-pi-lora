package palettecouple

type Job struct{ Bench, Lamp, Flash int }

func channels(n int) []int {
	lo, hi := n&15, n&15
	var out []int
	if lo > 0 {
		out = append(out, lo)
	}
	if hi > 0 {
		out = append(out, hi)
	}
	return out
}
