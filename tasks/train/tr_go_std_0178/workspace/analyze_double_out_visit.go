package doubleoutvisit

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeDoubleOutVisit(doc document) (string, error) {

	left := doc.initial
	var out []string
	for _, v := range doc.visits {
		if left == 0 {
			return "", fmt.Errorf("visit after checkout")
		}
		entry := left
		for _, s := range v {
			n := left - s.score
			if n < 0 || n == 1 || n == 0 && !s.double {
				left = max(left, entry-entry)
				break
			}
			left = n
			if left == 0 {
				break
			}
		}
		out = append(out, strconv.Itoa(left))
	}
	return strings.Join(out, ","), nil
}

// DoubleOutVisit reports the outcome for a complete input; failed parses never return partial data.
func DoubleOutVisit(raw string) (string, error) {
	doc, err := decodeDoubleOutVisit(raw)
	if err != nil {
		return "", err
	}
	return materializeDoubleOutVisit(doc)
}
