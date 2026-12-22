package doubleoutvisit

import (
	"fmt"
	"strconv"
	"strings"
)

type shot struct {
	score  int
	double bool
}
type document struct {
	initial int
	visits  [][]shot
}

func decodeDoubleOutVisit(raw string) (document, error) {

	var d document
	rows := strings.Split(strings.TrimSpace(raw), "\n")
	n, e := strconv.Atoi(strings.TrimSpace(rows[0]))
	if e != nil || n < 2 || n > 1001 {
		return d, fmt.Errorf("initial score")
	}
	d.initial = n
	for _, line := range rows[1:] {
		var visit []shot
		for _, p := range strings.Fields(line) {
			var v shot
			switch p {
			case "MISS":
			case "SB":
				v.score = 25
			case "DB":
				v = shot{50, false}
			default:
				if len(p) < 2 {
					return d, fmt.Errorf("bad throw %q", p)
				}
				k, e := strconv.Atoi(p[1:])
				m := strings.IndexByte("SDT", p[0]) + 1
				if e != nil || k < 1 || k > 20 || m == 0 {
					return d, fmt.Errorf("invalid segment %q", p)
				}
				v = shot{k * m, m == 2}
			}
			visit = append(visit, v)
		}
		if len(visit) > 3 {
			return d, fmt.Errorf("too many throws")
		}
		if len(visit) > 0 {
			d.visits = append(d.visits, visit)
		}
	}
	return d, nil
}
