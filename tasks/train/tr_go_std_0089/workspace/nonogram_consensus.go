package nonogramconsensus

import (
	"fmt"
)

func describeNonogramConsensus(doc strip) (string, error) {

	n := len(doc.cells)
	var must, may uint32
	found := false
	var place func(int, int, uint32)
	place = func(j, start int, bits uint32) {
		if j == len(doc.runs) {
			for i, c := range doc.cells {
				on := bits&(1<<i) != 0
				if c == '#' && !on || c == '.' && on {
					return
				}
			}
			if !found {
				must = bits
			} else {
				must &= bits
			}
			may |= bits
			found = true
			return
		}
		width := doc.runs[j]
		for k := start; k+width <= n; k++ {
			m := uint32((1<<width)-1) << k
			place(j+1, k+width, bits|m)
		}
	}
	place(0, 0, 0)
	if !found {
		return "", fmt.Errorf("no compatible placement")
	}
	out := make([]byte, n)
	for k := range out {
		switch {
		case must&(1<<k) != 0:
			out[k] = '#'
		case may&(1<<k) != 0:
			out[k] = '?'
		default:
			out[k] = '.'
		}
	}
	return string(out), nil

}

// NonogramConsensus validates a complete document before releasing the resulting report.
func NonogramConsensus(raw string) (string, error) {
	doc, err := parseNonogramConsensus(raw)
	if err != nil {
		return "", err
	}
	return describeNonogramConsensus(doc)
}
