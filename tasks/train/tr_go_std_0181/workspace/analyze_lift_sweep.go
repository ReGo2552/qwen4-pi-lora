package liftsweep

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeLiftSweep(doc document) (string, error) {

	keys := map[int]int{}
	for _, f := range doc.Cab {
		keys[f] |= 4
	}
	for _, h := range doc.Hall {
		if h[1] == 1 {
			keys[h[0]] |= 1
		} else {
			keys[h[0]] |= 2
		}
	}
	dir := 1
	if doc.Direction == "DOWN" {
		dir = -1
	}
	pos := doc.Start
	var stops []string
	for len(keys) > 0 {
		if pos < 0 || pos > 50 {
			return "", fmt.Errorf("sweep did not terminate")
		}
		mask := 1
		if dir < 0 {
			mask = 2
		}
		old := keys[pos]
		remain := old &^ (mask | 4)
		ahead := false
		for f, v := range keys {
			if (f-pos)*dir > 0 && v != 0 {
				ahead = true
				break
			}
		}
		if old&(mask|4) != 0 {
			remain = 0
		}
		if !ahead {
			dir = -dir
			remain = 0
		}
		if old != remain {
			stops = append(stops, strconv.Itoa(pos))
		}
		if remain == 0 {
			delete(keys, pos)
		} else {
			keys[pos] = remain
		}
		pos += dir
	}
	return strings.Join(stops, " "), nil
}

// LiftSweep reports the outcome for a complete input; failed parses never return partial data.
func LiftSweep(raw string) (string, error) {
	doc, err := decodeLiftSweep(raw)
	if err != nil {
		return "", err
	}
	return materializeLiftSweep(doc)
}
