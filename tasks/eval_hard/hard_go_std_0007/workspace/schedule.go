package main

import (
	"time"
)

func isOpen(in Input, local time.Time) bool {
	m := local.Hour()*60 + local.Minute()
	for _, w := range dayWindows(in, local) {
		if w.To > w.From && m >= w.From && m < w.To {
			return true
		}
		if w.To < w.From && m >= w.From {
			return true
		}
	}
	previous := local.AddDate(0, 0, -1)
	for _, w := range dayWindows(in, previous) {
		if w.To < w.From && m < w.To && len(dayWindows(in, local)) > 0 {
			return true
		}
	}
	return false
}
