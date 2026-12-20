package spoolbanks

type Job struct{ Frame, Bank, Tap int }

func related(a, b int) bool { return a > 0 && b > 0 && (a == b || a == 2*b || b == 3*a) }
