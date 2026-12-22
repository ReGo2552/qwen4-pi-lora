package endingitinerary

import (
	"fmt"
	"strings"
)

func materializeEndingItinerary(doc document) (string, error) {

	start := -1
	pass := 1
	var out []string
	for i := 0; i < len(doc); i++ {
		b := doc[i]
		if b.Forward && i != start {
			if start >= 0 {
				return "", fmt.Errorf("nested forward")
			}
			start = i
			pass = 1
		}
		if b.Ending == 0 || b.Ending == pass {
			out = append(out, b.Number)
		}
		if b.Backward {
			if pass == 1 {
				if start < 0 {
					start = 0
				}
				pass = 2
				i = start
			} else {
				start = -1
			}
		}
	}
	if start != -1 {
		return "", fmt.Errorf("unclosed forward")
	}
	return strings.Join(out, " "), nil
}

// EndingItinerary reports the outcome for a complete input; failed parses never return partial data.
func EndingItinerary(raw string) (string, error) {
	doc, err := decodeEndingItinerary(raw)
	if err != nil {
		return "", err
	}
	return materializeEndingItinerary(doc)
}
