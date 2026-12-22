package spinepaths

import (
	"fmt"
	"strings"
)

type document struct {
	names []string
	lines [][]string
}

func decodeSpinePaths(raw string) (document, error) {

	var d document
	r := strings.Split(strings.TrimSpace(raw), "\n")
	seen := map[string]bool{}
	for _, n := range strings.Split(r[0], "\t") {
		if n == "" || strings.ContainsAny(n, "+ ,") || seen[n] {
			return d, fmt.Errorf("invalid spine")
		}
		seen[n] = true
		d.names = append(d.names, n)
	}
	for _, line := range r[1:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		ops := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		ex := 0
		for _, op := range ops {
			switch op {
			case ".", "*^", "*v", "*-":
			case "*x":
				ex++
			default:
				return d, fmt.Errorf("unknown path")
			}
		}
		if ex != 0 && ex != 1 {
			return d, fmt.Errorf("unpaired exchange")
		}
		d.lines = append(d.lines, ops)
	}
	return d, nil
}
