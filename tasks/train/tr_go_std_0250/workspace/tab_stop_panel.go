package tabstoppanel

import (
	"fmt"
	"strconv"
	"strings"
)

// TabStopPanel is the entry point used by the local smoke tests.
func TabStopPanel(raw string) (string, error) {

	r := strings.Split(strings.TrimSpace(raw), "\n")
	w, e := strconv.Atoi(strings.TrimSpace(r[0]))
	if e != nil || w < 1 || w > 256 {
		return "", fmt.Errorf("invalid width")
	}
	st := map[int]bool{}
	for j := 8; j < w; j += 8 {
		st[j] = true
	}
	pos := 0
	var out []string
	for _, line := range r[1:] {
		a := strings.Fields(line)
		if len(a) == 0 {
			continue
		}
		if a[0] == "AT" {
			if len(a) != 2 {
				return "", fmt.Errorf("AT requires position")
			}
			p, e := strconv.Atoi(a[1])
			if e != nil || p < 0 || p >= w {
				return "", fmt.Errorf("column out of range")
			}
			pos = p
			continue
		}
		if len(a) != 1 {
			return "", fmt.Errorf("extra argument")
		}
		switch a[0] {
		case "SET":
			st[pos] = true
		case "CLR":
			delete(st, pos)
		case "CLEARALL":
			clear(st)
		case "HT", "CBT":
			d, edge := 1, w-1
			if a[0] == "CBT" {
				d, edge = -1, 0
			}
			next := edge
			for j := pos; j >= 0 && j < w; j += d {
				if st[j] {
					next = j
					break
				}
			}
			pos = next
			out = append(out, strconv.Itoa(pos))
		default:
			return "", fmt.Errorf("bad command")
		}
	}
	return strings.Join(out, ","), nil
}
