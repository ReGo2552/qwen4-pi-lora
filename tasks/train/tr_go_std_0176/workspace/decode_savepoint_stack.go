package savepointstack

import (
	"fmt"
	"strings"
)

type command struct{ op, k, v string }
type document []command

func decodeSavepointStack(raw string) (document, error) {

	var ops document
	for no, line := range strings.Split(raw, "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		c := command{op: f[0]}
		switch c.op {
		case "PUT":
			if len(f) != 3 {
				return nil, fmt.Errorf("PUT at %d", no+1)
			}
			c.k, c.v = f[1], f[2]
			if strings.ContainsAny(c.k, "=,") || strings.Contains(c.v, ",") {
				return nil, fmt.Errorf("invalid key/value delimiters")
			}
		case "SAVE", "BACK", "RELEASE":
			if len(f) != 2 {
				return nil, fmt.Errorf("marker at %d", no+1)
			}
			c.k = strings.TrimSpace(f[1])
		default:
			return nil, fmt.Errorf("unexpected command %q", f[0])
		}
		ops = append(ops, c)
	}
	return ops, nil
}
