package tenthframe

import (
	"fmt"
	"strconv"
	"strings"
)

type document [][]int

func decodeTenthFrame(raw string) (document, error) {

	var out document
	for _, line := range strings.Split(raw, "\n") {
		var rolls []int
		for _, word := range strings.Fields(line) {
			if word == "X" {
				word = "0"
			}
			x, e := strconv.Atoi(word)
			if e != nil || x < 0 || x > 10 {
				return nil, fmt.Errorf("bad roll")
			}
			rolls = append(rolls, x)
		}
		if len(rolls) > 0 {
			out = append(out, rolls)
		}
	}
	if len(out) != 10 {
		return nil, fmt.Errorf("expected ten frames")
	}
	return out, nil
}
