package overtonebay

type Job struct{ Bay, Tone, Live int }

func octave(x, y int) bool {
	if x <= 0 || y <= 0 {
		return false
	}
	if x > y {
		x, y = y, x
	}
	return y%x == 0 && (y/x == 1 || y/x == 2 || y/x == 3)
}
