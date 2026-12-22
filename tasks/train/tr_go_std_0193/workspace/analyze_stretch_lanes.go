package stretchlanes

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func materializeStretchLanes(doc document) (string, error) {

	s := strings.Count(doc.Samples, "#")
	budget := doc.Target - (len(doc.Samples) - s)
	if budget < 0 {
		return "", fmt.Errorf("fixed lane overflow")
	}
	var out []string
	k := 0
	for j, v := range doc.Samples {
		copies := 1
		if v == '#' {
			copies = budget/s + int(math.Floor(float64(k+1)/float64(s)))*(budget%s)
			k++
		}
		for c := 0; c < copies; c++ {
			out = append(out, strconv.Itoa(j))
		}
	}
	return strings.Join(out, ","), nil
}

// StretchLanes reports the outcome for a complete input; failed parses never return partial data.
func StretchLanes(raw string) (string, error) {
	doc, err := decodeStretchLanes(raw)
	if err != nil {
		return "", err
	}
	return materializeStretchLanes(doc)
}
