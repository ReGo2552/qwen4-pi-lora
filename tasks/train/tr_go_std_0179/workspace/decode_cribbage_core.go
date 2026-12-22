package cribbagecore

import (
	"fmt"
	"strings"
)

type document []int

func decodeCribbageCore(raw string) (document, error) {

	var cards document
	var count [14]int
	for _, r := range strings.Fields(strings.ToUpper(raw)) {
		if r == "10" {
			r = "J"
		}
		if len(r) != 1 {
			return nil, fmt.Errorf("bad rank")
		}
		n := strings.Index("A23456789TJQK", r) + 1
		if n == 0 {
			return nil, fmt.Errorf("unknown rank")
		}
		count[n]++
		if count[n] > 4 {
			return nil, fmt.Errorf("five of a rank")
		}
		cards = append(cards, n)
	}
	if len(cards) != 5 {
		return nil, fmt.Errorf("expected five cards")
	}
	return cards, nil
}
