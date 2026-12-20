package byoyomiperiods

import (
	"fmt"
	"strings"
)

func describeByoyomiPeriods(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "CLOCK" {
		return "", fmt.Errorf("clock settings required")
	}
	c := doc[0].number
	type clock struct{ main, periods int }
	state := map[string]clock{"B": {c[0], c[2]}, "W": {c[0], c[2]}}
	for _, m := range doc[1:] {
		if m.verb != "TURN" {
			return "", fmt.Errorf("second clock setup")
		}
		side := m.text[0]
		v := state[side]
		if v.periods <= 0 {
			return "", fmt.Errorf("move after flag")
		}
		dt := m.number[1]
		spent := min(v.main, dt)
		v.main -= spent
		extra := dt - spent
		if extra > 0 {
			v.periods -= extra / c[1]
		}
		state[side] = v
	}
	var summary []string
	for _, p := range []string{"B", "W"} {
		v := state[p]
		timeLeft := "flag"
		if v.periods > 0 {
			timeLeft = fmt.Sprintf("%d/%d", v.main, v.periods)
		}
		summary = append(summary, p+":"+timeLeft)
	}
	return strings.Join(summary, " "), nil

}

// ByoyomiPeriods validates a complete document before releasing the resulting report.
func ByoyomiPeriods(raw string) (string, error) {
	doc, err := parseByoyomiPeriods(raw)
	if err != nil {
		return "", err
	}
	return describeByoyomiPeriods(doc)
}
