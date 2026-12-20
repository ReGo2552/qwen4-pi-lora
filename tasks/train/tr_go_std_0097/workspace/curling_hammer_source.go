package curlinghammer

import (
	"fmt"
	"strconv"
	"strings"
)

type rock struct {
	team byte
	dist int
}
type sheet struct {
	hammer byte
	ends   [][]rock
}

func parseCurlingHammer(raw string) (sheet, error) {

	var s sheet
	rows := strings.Split(strings.TrimSpace(raw), "\n")
	switch rows[0] {
	case "hammer R":
		s.hammer = 'R'
	case "hammer Y":
		s.hammer = 'Y'
	default:
		return s, fmt.Errorf("hammer R or Y")
	}
	for _, row := range rows[1:] {
		var end []rock
		f := strings.Fields(row)
		if len(f) == 0 {
			return s, fmt.Errorf("empty row")
		}
		if len(f) == 1 && f[0] == "-" {
			s.ends = append(s.ends, nil)
			continue
		}
		for _, w := range f {
			if len(w) < 3 || w[1] != ':' || !strings.ContainsRune("RY", rune(w[0])) {
				return s, fmt.Errorf("invalid rock")
			}
			n, e := strconv.Atoi(w[2:])
			if e != nil || n < 0 {
				return s, fmt.Errorf("distance")
			}
			if n < 100 {
				end = append(end, rock{w[0], n})
			}
		}
		s.ends = append(s.ends, end)
	}
	return s, nil

}
