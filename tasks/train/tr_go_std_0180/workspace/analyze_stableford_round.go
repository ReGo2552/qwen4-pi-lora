package stablefordround

import (
	"strconv"
	"strings"
)

func materializeStablefordRound(doc document) (string, error) {

	var scores []string
	sum := 0
	n := len(doc.Holes)
	for _, h := range doc.Holes {
		given := doc.Handicap / n
		if h.Index < doc.Handicap%n {
			given++
		}
		points := 0
		if h.Gross >= 0 {
			points = max(0, 2+h.Par-h.Gross+given)
		}
		sum += points
		scores = append(scores, strconv.Itoa(points))
	}
	return strings.Join(scores, ",") + ":" + strconv.Itoa(sum), nil
}

// StablefordRound reports the outcome for a complete input; failed parses never return partial data.
func StablefordRound(raw string) (string, error) {
	doc, err := decodeStablefordRound(raw)
	if err != nil {
		return "", err
	}
	return materializeStablefordRound(doc)
}
