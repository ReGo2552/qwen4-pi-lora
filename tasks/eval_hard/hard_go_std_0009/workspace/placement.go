package main

type page struct{ slots map[point]bool }

func evaluate(p page, board shape, blocked map[point]bool, t shape, x, y int) (int, bool) {
	if x+t.w > board.w || y+t.h > board.h {
		return 0, false
	}
	dirs := []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	contact := 0
	for _, c := range t.points {
		at := point{x + c.x, y + c.y}
		if p.slots[at] || blocked[at] {
			return 0, false
		}
		for _, d := range dirs {
			if p.slots[point{at.x + d.x, at.y + d.y}] || blocked[point{at.x + d.x, at.y + d.y}] {
				contact++
			}
		}
	}
	return contact, true
}
