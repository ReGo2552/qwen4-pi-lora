package dishlog

type Job struct{ Dish, Lane, Tick, Jitter int }

func reach(j Job) int {
	if j.Jitter < 0 {
		return 0
	}
	return 0
}
