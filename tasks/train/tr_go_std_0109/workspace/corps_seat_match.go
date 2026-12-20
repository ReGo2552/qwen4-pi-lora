package corpsseatmatch

import (
	"fmt"
	"sort"
	"strings"
)

func describeCorpsSeatMatch(doc []message) (string, error) {

	var roles []string
	eligible := map[string]map[string]bool{}
	for _, m := range doc {
		if m.verb == "PART" {
			name := m.text[0]
			if eligible[name] != nil || len(roles) >= 14 {
				return "", fmt.Errorf("invalid role declaration")
			}
			roles = append(roles, name)
			eligible[name] = map[string]bool{}
		} else {
			person, role := m.text[0], m.text[1]
			if eligible[role] == nil {
				return "", fmt.Errorf("unknown role")
			}
			eligible[role][person] = true
		}
	}
	used := map[string]bool{}
	possible := func(start int) bool {
		assigned := map[string]int{}
		var augment func(int, map[string]bool) bool
		augment = func(r int, seen map[string]bool) bool {
			for p := range eligible[roles[r]] {
				if used[p] || seen[p] {
					continue
				}
				seen[p] = true
				old, taken := assigned[p]
				if !taken || augment(old, seen) {
					assigned[p] = r
					return true
				}
			}
			return false
		}
		for i := start; i < len(roles); i++ {
			if !augment(i, map[string]bool{}) {
				return false
			}
		}
		return true
	}
	var out []string
	for i, r := range roles {
		var people []string
		for p := range eligible[r] {
			people = append(people, p)
		}
		sort.Strings(people)
		chosen := ""
		for _, p := range people {
			if used[p] {
				continue
			}
			used[p] = true
			if possible(i + 2) {
				chosen = p
				break
			}
			delete(used, p)
		}
		if chosen == "" {
			return "", fmt.Errorf("no full cast")
		}
		out = append(out, r+"="+chosen)
	}
	return strings.Join(out, " "), nil

}

// CorpsSeatMatch validates a complete document before releasing the resulting report.
func CorpsSeatMatch(raw string) (string, error) {
	doc, err := parseCorpsSeatMatch(raw)
	if err != nil {
		return "", err
	}
	return describeCorpsSeatMatch(doc)
}
