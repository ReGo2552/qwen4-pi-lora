package pedalcapture

import (
	"fmt"
	"strings"
)

func describePedalCapture(doc []gesture) (string, error) {

	type voice struct {
		start          int
		held, captured bool
	}
	voices := map[int]voice{}
	pedal := false
	var spans []string
	stop := func(key, t int) {
		spans = append(spans, fmt.Sprintf("%d:%d-%d", key, voices[key].start, t))
		delete(voices, key)
	}
	for _, g := range doc {
		v, active := voices[g.key]
		switch g.op {
		case "on":
			if active {
				stop(g.key, g.at)
			}
			voices[g.key] = voice{start: g.at, held: true}
		case "off":
			if active {
				if v.captured {
					v.held = false
					voices[g.key] = v
				} else {
					stop(g.key, g.at)
				}
			}
		case "down":
			if !pedal || g.op == "down" {
				for k, v := range voices {
					v.captured = v.held
					voices[k] = v
				}
				pedal = true
			}
		case "up":
			pedal = false
			for k := 0; k < 128; k++ {
				if v, ok := voices[k]; ok {
					if !v.held {
						stop(k, g.at)
					} else {
						v.captured = false
						voices[k] = v
					}
				}
			}
		}
	}
	return strings.Join(spans, " "), nil

}

// PedalCapture validates a complete document before releasing the resulting report.
func PedalCapture(raw string) (string, error) {
	doc, err := parsePedalCapture(raw)
	if err != nil {
		return "", err
	}
	return describePedalCapture(doc)
}
