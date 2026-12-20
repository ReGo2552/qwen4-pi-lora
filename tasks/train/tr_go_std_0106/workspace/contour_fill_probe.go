package contourfillprobe

import (
	"fmt"
	"strings"
)

func describeContourFillProbe(doc []message) (string, error) {

	type point struct{ x, y int }
	var loops [][]point
	var path []point
	var replies []string
	for _, m := range doc {
		switch m.verb {
		case "MOVE":
			if path != nil {
				return "", fmt.Errorf("open contour")
			}
			path = []point{{m.number[0], m.number[1]}}
		case "LINE":
			if path == nil {
				return "", fmt.Errorf("no contour")
			}
			path = append(path, point{m.number[0], m.number[1]})
		case "CLOSE":
			if len(path) < 3 {
				return "", fmt.Errorf("short contour")
			}
			loops = append(loops, path)
			path = nil
		case "TEST":
			if path != nil {
				return "", fmt.Errorf("unfinished contour")
			}
			x, y := m.number[0], m.number[1]
			inside, edge := false, false
			for _, loop := range loops {
				for i, a := range loop {
					b := loop[(i+1)%len(loop)]
					cross := (b.x-a.x)*(y-a.y) - (b.y-a.y)*(x-a.x)
					if cross == 0 && x >= min(a.x, b.x) && x <= max(a.x, b.x) && y >= min(a.y, b.y) && y <= max(a.y, b.y) {
						edge = true
						break
					}
					if (a.y > y) != (b.y > y) && (cross > 0) == (b.y > a.y) {
						inside = !inside
					}
				}
			}
			ans := "out"
			if inside {
				ans = "in"
			} else if edge {
				ans = "edge"
			}
			replies = append(replies, ans)
		}
	}
	if path != nil {
		return "", fmt.Errorf("unclosed contour")
	}
	return strings.Join(replies, " "), nil

}

// ContourFillProbe validates a complete document before releasing the resulting report.
func ContourFillProbe(raw string) (string, error) {
	doc, err := parseContourFillProbe(raw)
	if err != nil {
		return "", err
	}
	return describeContourFillProbe(doc)
}
