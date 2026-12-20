package nonogramconsensus

import (
	"fmt"
	"strconv"
	"strings"
)

type strip struct {
	cells string
	runs  []int
}

func parseNonogramConsensus(raw string) (strip, error) {

	var s strip
	a, b, ok := strings.Cut(strings.TrimSpace(raw), ";")
	if !ok || len(a) < 1 || len(a) > 20 || strings.Trim(a, "#.?") != "" {
		return s, fmt.Errorf("invalid strip")
	}
	s.cells = a
	if b == "-" {
		return s, fmt.Errorf("no clues")
	}
	used := 0
	for _, word := range strings.Split(b, ",") {
		n, e := strconv.Atoi(word)
		if e != nil || n <= 0 || n > 20 {
			return s, fmt.Errorf("invalid run")
		}
		if len(s.runs) > 0 {
			used++
		}
		used += n
		s.runs = append(s.runs, n)
	}
	if used > len(a) {
		return s, fmt.Errorf("clues too long")
	}
	return s, nil

}
