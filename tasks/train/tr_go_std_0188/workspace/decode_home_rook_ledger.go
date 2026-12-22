package homerookledger

import (
	"fmt"
	"strings"
)

type move struct{ piece, from, to, capture string }
type document struct {
	initial string
	turns   []move
}

func square(s string) bool {
	return len(s) == 2 && s[0] >= 'a' && s[0] <= 'h' && s[1] >= '1' && s[1] <= '8'
}
func decodeHomeRookLedger(raw string) (document, error) {

	var d document
	rows := strings.Split(strings.TrimSpace(raw), "\n")
	d.initial = strings.TrimSpace(rows[0])
	if d.initial != "-" {
		if d.initial == "" {
			return d, fmt.Errorf("empty rights")
		}
		for _, r := range d.initial {
			if !strings.ContainsRune("KQkq", r) || strings.Count(d.initial, string(r)) != 1 {
				return d, fmt.Errorf("invalid rights")
			}
		}
	}
	for _, row := range rows[1:] {
		v := strings.Fields(row)
		if len(v) == 0 {
			continue
		}
		if len(v) != 4 {
			return d, fmt.Errorf("four fields per move")
		}
		a, b := strings.ToLower(v[1]), strings.TrimSpace(v[2])
		if !square(a) || !square(b) || len(v[0]) != 1 || !strings.Contains("KQRBNPkqrbnp", v[0]) || len(v[3]) != 1 || !strings.Contains("-KQRBNPkqrbnp", v[3]) {
			return d, fmt.Errorf("invalid move")
		}
		d.turns = append(d.turns, move{v[0], a, b, v[3]})
	}
	return d, nil
}
