package netenergytariffs

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type entry struct{ at, v int }
type ledger struct{ readings, rates []entry }

func parseNetEnergyTariffs(raw string) (ledger, error) {

	var l ledger
	seen := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 3 {
			return l, fmt.Errorf("three columns")
		}
		t, e := strconv.Atoi(f[1])
		v, err := strconv.Atoi(f[2])
		if e != nil || err != nil || t < 0 || t > 1440 || v < 0 {
			return l, fmt.Errorf("invalid reading")
		}
		k := fmt.Sprintf("%s:%d", f[0], t)
		if seen[k] {
			return l, fmt.Errorf("duplicate minute")
		}
		seen[k] = true
		switch f[0] {
		case "RATE":
			if v > 1000 {
				return l, fmt.Errorf("rate out of range")
			}
			l.rates = append(l.rates, entry{t, v})
		case "READ":
			if v > 1000000 {
				return l, fmt.Errorf("reading out of range")
			}
			l.readings = append(l.readings, entry{t, v})
		default:
			return l, fmt.Errorf("unknown row")
		}
	}
	for _, rows := range [][]entry{l.rates} {
		sort.Slice(rows, func(i, j int) bool { return rows[i].at < rows[j].at })
	}
	if len(l.rates) == 0 || l.rates[0].at != 0 || len(l.readings) < 2 {
		return l, fmt.Errorf("incomplete log")
	}
	return l, nil

}
