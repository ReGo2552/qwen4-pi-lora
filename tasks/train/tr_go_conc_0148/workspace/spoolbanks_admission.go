package spoolbanks

func Conflict(a, b Job) bool {
	return a.Frame == b.Frame && related(a.Bank, b.Bank) && (a.Tap == b.Tap || a.Tap == 0 && b.Tap == 0)
}
