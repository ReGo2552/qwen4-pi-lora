package tapemarks

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type command struct {
	k string
	n int
}
type document struct {
	tape []string
	ops  []command
}

func decodeTapeMarks(raw string) (document, error) {

	var d document
	rows := strings.Split(raw, "\n")
	d.tape = slices.Compact(strings.Fields(rows[0]))
	for _, line := range rows[1:] {
		w := strings.Fields(line)
		if len(w) == 0 {
			continue
		}
		c := command{k: w[0]}
		switch c.k {
		case "READ", "REW":
			if len(w) != 1 {
				return d, fmt.Errorf("spurious operand")
			}
		case "FSF", "BSR":
			if len(w) != 2 {
				return d, fmt.Errorf("missing count")
			}
			n, e := strconv.Atoi(w[1])
			if e != nil || n < 0 {
				return d, fmt.Errorf("invalid count")
			}
			c.n = n
		default:
			return d, fmt.Errorf("unknown command")
		}
		d.ops = append(d.ops, c)
	}
	return d, nil
}
