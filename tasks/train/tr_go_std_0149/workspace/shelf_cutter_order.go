package shelfcutterorder

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func ShelfCutterOrder(raw string) (string, error) {

	type shelf struct {
		raw, cl, letter, frac string
		num                   int
	}
	var cards []shelf
	re := regexp.MustCompile("^([A-Z]{1,3})[[:blank:]]+([0-9]{1,4})[[:blank:]]+[.]([A-Z])([0-9]+)$")
	for _, line := range strings.Split(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		m := re.FindStringSubmatch(line)
		if m == nil {
			return "", fmt.Errorf("invalid shelf mark")
		}
		n, _ := strconv.Atoi(m[2])
		cards = append(cards, shelf{line, m[1], m[3], m[4], n})
	}
	sort.SliceStable(cards, func(i, j int) bool {
		a, b := cards[i], cards[j]
		if a.cl != b.cl {
			return a.cl < b.cl
		}
		if a.num != b.num {
			return a.num < b.num
		}
		if a.letter != b.letter {
			return a.letter < b.letter
		}
		return a.frac < b.frac
	})
	var out []string
	for _, p := range cards {
		out = append(out, p.raw)
	}
	return strings.Join(out, "\n"), nil

}
