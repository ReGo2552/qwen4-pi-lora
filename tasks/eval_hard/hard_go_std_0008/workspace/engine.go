package main

import (
	"errors"
	"math/big"
)

func Solve(in Input) (Output, error) {
	g, e := inventory(in.Links)
	if e != nil {
		return nil, e
	}
	coords, e := chart(g)
	if e != nil {
		return nil, e
	}
	out := []string{}
	for _, q := range in.Queries {
		a, e := number(q.Amount)
		if e != nil {
			return nil, e
		}
		if !nameOK(q.From) || !nameOK(q.To) {
			return nil, errors.New("bad unit name")
		}
		f, okF := coords[q.From]
		t, okT := coords[q.To]
		if !okF || !okT {
			out = append(out, "unavailable")
			continue
		}
		ratio := new(big.Rat).Quo(t.value, f.value)
		out = append(out, new(big.Rat).Mul(a, ratio).RatString())
	}
	return out, nil
}
