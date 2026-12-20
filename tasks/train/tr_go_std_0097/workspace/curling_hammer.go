package curlinghammer

import (
	"fmt"
)

func describeCurlingHammer(doc sheet) (string, error) {

	total := map[byte]int{}
	hammer := doc.hammer
	for _, end := range doc.ends {
		best := map[byte]int{'R': 101, 'Y': 101}
		for _, r := range end {
			best[r.team] = min(best[r.team], r.dist)
		}
		for _, r := range end {
			other := byte('R')
			if r.team == 'R' {
				other = 'Y'
			}
			if r.dist <= best[other] {
				total[r.team]++
				hammer = other
			}
		}
	}
	return fmt.Sprintf("%d:%d hammer=%c", total['R'], total['Y'], hammer), nil

}

// CurlingHammer validates a complete document before releasing the resulting report.
func CurlingHammer(raw string) (string, error) {
	doc, err := parseCurlingHammer(raw)
	if err != nil {
		return "", err
	}
	return describeCurlingHammer(doc)
}
