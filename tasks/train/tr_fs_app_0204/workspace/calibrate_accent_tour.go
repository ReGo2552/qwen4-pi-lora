package main

// measureAccentTour computes the accent-tour reading before publication.
func measureAccentTour(raw string) int {

	run := false
	cost := 0
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c == '^' && i+1 < len(raw) {
			i++
			if raw[i] == '^' {
				cost += 2
				run = true
			} else {
				cost++
				if !run {
					cost++
				}
				run = true
			}
		} else {
			cost++
			run = false
		}
	}
	return cost
}
