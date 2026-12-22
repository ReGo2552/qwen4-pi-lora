package activationspans

import (
	"fmt"
	"strconv"
	"strings"
)

type event struct {
	tick   int
	op, id string
}
type document []event

func decodeActivationSpans(raw string) (document, error) {

	var d document
	prev := -1
	for _, s := range strings.Split(raw, "\n") {
		f := strings.Fields(s)
		if len(f) == 0 {
			continue
		}
		if len(f) < 2 {
			return nil, fmt.Errorf("short event")
		}
		n, e := strconv.Atoi(f[0])
		if e != nil || n < 0 || n <= prev {
			return nil, fmt.Errorf("nonmonotonic tick")
		}
		prev = n
		ev := event{tick: n, op: f[1]}
		switch ev.op {
		case "end":
			if len(f) != 2 {
				return nil, fmt.Errorf("end operand")
			}
		case "activate", "deactivate":
			if len(f) != 3 {
				return nil, fmt.Errorf("lifeline required")
			}
			ev.id = f[2]
		default:
			return nil, fmt.Errorf("bad event")
		}
		d = append(d, ev)
	}
	return d, nil
}
