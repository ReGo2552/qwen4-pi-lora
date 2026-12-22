package stablefordround

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type hole struct{ Par, Index, Gross int }
type document struct {
	Handicap int
	Holes    []hole
}

func decodeStablefordRound(raw string) (document, error) {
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

	n := len(d.Holes)
	if n == 0 || d.Handicap < 0 || d.Handicap > 999 {
		return d, fmt.Errorf("bad round")
	}
	seen := map[int]bool{}
	for k := range d.Holes {
		h := &d.Holes[k]
		if h.Index < 1 || h.Index > n || h.Par < 1 || h.Par > 9 || h.Gross < 0 || seen[h.Index] {
			return d, fmt.Errorf("invalid hole %d", k+1)
		}
		seen[h.Index] = true
		if h.Gross == 0 {
			h.Gross = h.Par
		}
	}
	return d, nil
}
