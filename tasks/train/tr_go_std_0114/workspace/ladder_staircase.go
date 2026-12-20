package ladderstaircase

import (
	"fmt"
	"strings"
)

func describeLadderStaircase(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "SET" {
		return "", fmt.Errorf("missing setup")
	}
	cfg := doc[0].number
	lo, hi, n, jump := cfg[0], cfg[1], cfg[2], cfg[3]
	if lo > n || n > hi {
		return "", fmt.Errorf("initial level outside range")
	}
	last, series, revs := 0, 0, 0
	var out []string
	for _, m := range doc[1:] {
		switch m.verb {
		case "ASK":
			out = append(out, fmt.Sprintf("%d/%d/%d", n, jump, revs))
		case "SCORE":
			dir := -1
			if m.text[0] == "ok" {
				series++
				if series != 2 {
					continue
				}
				dir = 1
			}
			series = 0
			next := max(lo, min(hi, n+dir*jump))
			if next == n {
				last = dir
				continue
			}
			if last != 0 && dir != last {
				revs++
				if revs%2 == 0 {
					jump = max(1, jump/2)
				}
			}
			last = dir
			n = next
		default:
			return "", fmt.Errorf("second setup")
		}
	}
	return strings.Join(out, "\n"), nil

}

// LadderStaircase validates a complete document before releasing the resulting report.
func LadderStaircase(raw string) (string, error) {
	doc, err := parseLadderStaircase(raw)
	if err != nil {
		return "", err
	}
	return describeLadderStaircase(doc)
}
