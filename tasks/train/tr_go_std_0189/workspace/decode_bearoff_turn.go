package bearoffturn

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Points []int
	Dice   []int
	orders [][]int
}

func decodeBearoffTurn(raw string) (document, error) {
	var d document
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&d); e != nil {
		return d, e
	}
	var extra any
	if e := dec.Decode(&extra); e != io.EOF {
		return d, fmt.Errorf("extra data after document")
	}

	if len(d.Points) != 6 || len(d.Dice) != 2 {
		return d, fmt.Errorf("six home points and two dice required")
	}
	sum := 0
	for _, p := range d.Points {
		if p < 0 || p > 15 {
			return d, fmt.Errorf("invalid point")
		}
		sum += p
	}
	if sum > 15 {
		return d, fmt.Errorf("too many pieces")
	}
	a, b := d.Dice[0], d.Dice[1]
	if a < 1 || b < 1 || a > 6 || b > 6 {
		return d, fmt.Errorf("invalid die")
	}
	if a == b {
		d.orders = [][]int{{a, a}}
	} else {
		d.orders = [][]int{{a, b}, {b, a}}
	}
	return d, nil
}
