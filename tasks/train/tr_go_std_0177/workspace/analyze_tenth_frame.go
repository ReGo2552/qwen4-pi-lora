package tenthframe

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeTenthFrame(doc document) (string, error) {

	var all []int
	var starts [10]int
	for j, r := range doc {
		starts[j] = len(all)
		all = append(all, r...)
		if j < 9 {
			if (r[0] == 10 && len(r) != 1) || (r[0] < 10 && (len(r) != 2 || r[0]+r[1] > 10)) {
				return "", fmt.Errorf("invalid frame %d", j+1)
			}
		} else {
			if len(r) < 2 {
				return "", fmt.Errorf("missing last roll")
			}
			if r[0] == 10 {
				if len(r) != 3 || (r[1] < 10 && r[1]+r[2] > 10) {
					return "", fmt.Errorf("strike bonus")
				}
			} else {
				if r[0]+r[1] > 10 || (r[0]+r[1] == 10 && len(r) != 3) || (r[0]+r[1] < 10 && len(r) != 2) {
					return "", fmt.Errorf("final spare or open")
				}
			}
		}
	}
	sum := 0
	var out []string
	for j, r := range doc {
		for _, v := range r {
			sum += v
		}
		if j < 9 {
			next := starts[j+1]
			if r[0] == 10 {
				sum += all[next] + all[next]
			} else if r[0]+r[1] == 10 {
				sum += all[next]
			}
		}
		out = append(out, strconv.Itoa(sum))
	}
	return strings.Join(out, " "), nil
}

// TenthFrame reports the outcome for a complete input; failed parses never return partial data.
func TenthFrame(raw string) (string, error) {
	doc, err := decodeTenthFrame(raw)
	if err != nil {
		return "", err
	}
	return materializeTenthFrame(doc)
}
