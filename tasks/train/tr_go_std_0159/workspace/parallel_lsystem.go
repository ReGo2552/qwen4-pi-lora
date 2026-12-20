package parallellsystem

import (
	"fmt"
	"strconv"
	"strings"
)

func ParallelLsystem(raw string) (string, error) {

	lines := strings.Split(raw, "\n")
	if len(lines) > 2 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) < 2 {
		return "", fmt.Errorf("need generations and axiom")
	}
	steps, e := strconv.Atoi(lines[0])
	if e != nil || steps < 0 || steps > 12 {
		return "", fmt.Errorf("generation count")
	}
	word := lines[1]
	rules := map[rune]string{}
	for _, l := range lines[2:] {
		k, v, ok := strings.Cut(l, "=")
		rk := []rune(k)
		if !ok || len(rk) != 1 {
			return "", fmt.Errorf("invalid rule")
		}
		if _, seen := rules[rk[0]]; seen {
			return "", fmt.Errorf("duplicate rule")
		}
		rules[rk[0]] = v
	}
	if len(word) > 65536 {
		return "", fmt.Errorf("axiom too large")
	}
	for i := 0; i < steps; i++ {
		var next strings.Builder
		for _, r := range word {
			if v := rules[r]; v != "" {
				next.WriteString(v)
			} else {
				next.WriteRune(r)
			}
			if next.Len() > 65536 {
				return "", fmt.Errorf("generation too long")
			}
		}
		word = next.String()
	}
	return word, nil

}
