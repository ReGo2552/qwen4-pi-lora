package homerookledger

import (
	"strings"
)

func materializeHomeRookLedger(doc document) (string, error) {

	rights := doc.initial
	corner := map[string]string{"Ra1": "Q", "Rh1": "K", "ra8": "q", "rh8": "k"}
	var out []string
	drop := func(s string) {
		for _, c := range s {
			rights = strings.ReplaceAll(rights, string(c), "")
		}
	}
	for _, m := range doc.turns {
		if m.piece == "K" {
			drop("KQ")
		}
		if m.piece == "k" {
			drop("kq")
		}
		drop(corner[m.piece+m.from])
		drop(corner[m.capture+m.from])
		res := ""
		for _, c := range "KQkq" {
			if strings.ContainsRune(rights, c) {
				res += string(c)
			}
		}
		if res == "" {
			res = "-"
		}
		out = append(out, res)
	}
	return strings.Join(out, " "), nil
}

// HomeRookLedger reports the outcome for a complete input; failed parses never return partial data.
func HomeRookLedger(raw string) (string, error) {
	doc, err := decodeHomeRookLedger(raw)
	if err != nil {
		return "", err
	}
	return materializeHomeRookLedger(doc)
}
