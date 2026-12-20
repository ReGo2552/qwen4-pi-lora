package clockedbuscapture

import (
	"fmt"
	"strings"
)

func describeClockedBusCapture(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "WIDTH" {
		return "", fmt.Errorf("WIDTH header required")
	}
	width := doc[0].number[0]
	clock, bus, gate := false, 0, true
	lastTick := -1
	var out []string
	for i := 1; i < len(doc); {
		if doc[i].verb == "WIDTH" {
			return "", fmt.Errorf("cannot resize")
		}
		tick := doc[i].number[0]
		if tick < lastTick {
			return "", fmt.Errorf("time reversal")
		}
		lastTick = tick
		old := clock
		for i < len(doc) && doc[i].verb != "WIDTH" && doc[i].number[0] == tick {
			m := doc[i]
			switch m.verb {
			case "clock":
				clock = m.text[1] == "1"
			case "enable":
				gate = m.text[1] == "1"
			case "data":
				bus = m.number[1]
				if bus >= 1<<width {
					return "", fmt.Errorf("bus overflow")
				}
			}
			i++
		}
		if clock != old && gate {
			out = append(out, fmt.Sprintf("%d=%d", tick, bus))
		}
	}
	return strings.Join(out, " "), nil

}

// ClockedBusCapture validates a complete document before releasing the resulting report.
func ClockedBusCapture(raw string) (string, error) {
	doc, err := parseClockedBusCapture(raw)
	if err != nil {
		return "", err
	}
	return describeClockedBusCapture(doc)
}
