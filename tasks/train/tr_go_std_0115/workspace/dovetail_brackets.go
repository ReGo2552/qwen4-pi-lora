package dovetailbrackets

import (
	"fmt"
	"sort"
	"strings"
)

func describeDovetailBrackets(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "SPACE" {
		return "", fmt.Errorf("missing SPACE")
	}
	capacity := doc[0].number[0]
	type slot struct{ lane, a, b int }
	live := map[string]slot{}
	var messages []string
	for _, m := range doc[1:] {
		switch m.verb {
		case "BOOK", "MOVE":
			id := m.text[0]
			a, b := m.number[1], m.number[2]
			old, exists := live[id]
			if exists != (m.verb == "MOVE") || b <= a {
				return "", fmt.Errorf("illegal booking")
			}
			fits := func(l int) bool {
				for name, s := range live {
					if name != id && s.lane == l && a <= s.b && s.a <= b {
						return false
					}
				}
				return true
			}
			pick := 0
			if exists && fits(old.lane) {
				pick = old.lane
			} else {
				for l := 1; l <= capacity; l++ {
					if fits(l) {
						pick = l
						break
					}
				}
			}
			if pick > 0 {
				live[id] = slot{pick, a, b}
			}
		case "DROP":
			if _, ok := live[m.text[0]]; !ok {
				return "", fmt.Errorf("unknown scene")
			}
			delete(live, m.text[0])
		case "LIST":
			var names []string
			for id := range live {
				names = append(names, id)
			}
			sort.Strings(names)
			var row []string
			for _, id := range names {
				s := live[id]
				row = append(row, fmt.Sprintf("%s@%d:%d-%d", id, s.lane, s.a, s.b))
			}
			str := strings.Join(row, " ")
			if str == "" {
				str = "-"
			}
			messages = append(messages, str)
		default:
			return "", fmt.Errorf("second SPACE")
		}
	}
	return strings.Join(messages, "\n"), nil

}

// DovetailBrackets validates a complete document before releasing the resulting report.
func DovetailBrackets(raw string) (string, error) {
	doc, err := parseDovetailBrackets(raw)
	if err != nil {
		return "", err
	}
	return describeDovetailBrackets(doc)
}
