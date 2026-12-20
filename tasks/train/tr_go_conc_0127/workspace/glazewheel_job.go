package glazewheel

type Job struct{ Wheel, Slot, Reach, Spray int }

func pos(x int) int { return (x%12 + 12) % 12 }
func distance(a, b int) int {
	d := pos(a) - pos(b)
	if d < 0 {
		d = -d
	}
	if d > 6 {
		d = d - 6
	}
	return d
}
