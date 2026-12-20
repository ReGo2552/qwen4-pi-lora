package ldrawhierarchy

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type fieldRule struct {
	lo, hi   int
	isNumber bool
	atoms    []string
}
type message struct {
	verb   string
	text   []string
	number []int
}

func numeric(lo, hi int) fieldRule       { return fieldRule{lo: lo, hi: hi, isNumber: true} }
func literal(tokens ...string) fieldRule { return fieldRule{atoms: tokens} }

var signature = map[string][]fieldRule{
	"MODEL": {literal()},
	"DOT":   {literal(), numeric(-1000, 1000), numeric(-1000, 1000)},
	"USE":   {literal(), numeric(-1000, 1000), numeric(-1000, 1000), numeric(0, 2)},
	"END":   {},
	"SHOW":  {literal()},
}

func parseLdrawHierarchy(raw string) ([]message, error) {

	var items []message
	for index, line := range strings.Split(raw, "\n") {
		text, _, _ := strings.Cut(line, ";")
		f := strings.Fields(text)
		if len(f) == 0 {
			continue
		}
		rules, ok := signature[f[0]]
		if !ok || len(rules) != len(f)-1 {
			return nil, fmt.Errorf("line %d: unexpected command or arity", index+1)
		}
		m := message{verb: f[0], text: f[1:], number: make([]int, len(rules))}
		for k, rule := range rules {
			word := m.text[k]
			if rule.isNumber {
				n, e := strconv.Atoi(word)
				if e != nil || n < rule.lo || n > rule.hi {
					return nil, fmt.Errorf("line %d field %d: out of range", index+1, k+1)
				}
				m.number[k] = n
			} else if len(rule.atoms) > 0 && !slices.Contains(rule.atoms, word) {
				return nil, fmt.Errorf("line %d: invalid choice %q", index+1, word)
			}
		}
		items = append(items, m)
	}
	return items, nil

}
