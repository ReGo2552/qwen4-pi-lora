package alternativelinks

import (
	"fmt"
	"strconv"
	"strings"
)

type command struct {
	op, name string
	priority int
	slaves   map[string]string
}
type document []command

func decodeAlternativeLinks(raw string) (document, error) {

	var out document
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" || line[0] == '#' {
			continue
		}
		w := strings.Fields(line)
		c := command{op: w[0]}
		switch c.op {
		case "INSTALL":
			if len(w) < 3 {
				return nil, fmt.Errorf("install operands")
			}
			var e error
			c.name = w[1]
			c.priority, e = strconv.Atoi(w[2])
			if e != nil {
				return nil, e
			}
			c.slaves = map[string]string{}
			for _, s := range w[3:] {
				k, v, ok := strings.Cut(s, "=")
				if _, exists := c.slaves[k]; exists || !ok || k == "" || v == "" {
					return nil, fmt.Errorf("slave argument")
				}
				c.slaves[k] = v
			}
		case "PICK", "REMOVE":
			if len(w) != 2 {
				return nil, fmt.Errorf("one name required")
			}
			c.name = w[1]
		case "AUTO", "SHOW":
			if len(w) != 1 {
				return nil, fmt.Errorf("extra operand")
			}
		default:
			return nil, fmt.Errorf("bad instruction")
		}
		if c.name == "-" {
			return nil, fmt.Errorf("reserved name")
		}
		out = append(out, c)
	}
	return out, nil
}
