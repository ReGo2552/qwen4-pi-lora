package pedalcapture

import (
	"fmt"
	"strconv"
	"strings"
)

type gesture struct {
	at, key int
	op      string
}

func parsePedalCapture(raw string) ([]gesture, error) {

	var out []gesture
	prev := -1
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) < 2 {
			return nil, fmt.Errorf("short event")
		}
		at, e := strconv.Atoi(f[0])
		if e != nil || at < 0 || at <= prev {
			return nil, fmt.Errorf("timestamp")
		}
		prev = at
		g := gesture{at: at, op: f[1]}
		switch g.op {
		case "down", "up":
			if len(f) != 2 {
				return nil, fmt.Errorf("pedal arguments")
			}
		case "on", "off":
			if len(f) != 3 {
				return nil, fmt.Errorf("key required")
			}
			g.key, e = strconv.Atoi(f[2])
			if e != nil || g.key < 0 || g.key > 127 {
				return nil, fmt.Errorf("invalid key")
			}
		default:
			return nil, fmt.Errorf("unknown event")
		}
		out = append(out, g)
	}
	return out, nil

}
