package liftsweep

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Start     int
	Direction string
	Cab       []int
	Hall      [][]int
}

func decodeLiftSweep(raw string) (document, error) {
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

	if d.Direction == "" {
		d.Direction = "DOWN"
	}
	if d.Start < 0 || d.Start > 50 || (d.Direction != "UP" && d.Direction != "DOWN") {
		return d, fmt.Errorf("invalid lift")
	}
	for _, p := range d.Cab {
		if p < 0 || p > 50 {
			return d, fmt.Errorf("bad cab floor")
		}
	}
	for _, h := range d.Hall {
		if len(h) != 2 || h[0] < 0 || h[0] > 50 || (h[1] != 1 && h[1] != -1) {
			return d, fmt.Errorf("bad hall key")
		}
	}
	return d, nil
}
