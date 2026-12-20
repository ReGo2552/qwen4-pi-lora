package main

import (
	"errors"
	"math/big"
	"strings"
)

type Link struct{ Left, Right, Factor string }
type Query struct{ From, To, Amount string }
type Input struct {
	Links   []Link
	Queries []Query
}
type Output = []string
type edge struct {
	name   string
	factor *big.Rat
}
type coordinate struct {
	root  string
	value *big.Rat
}

func number(s string) (*big.Rat, error) {
	pieces := strings.Split(s, "/")
	if len(pieces) > 2 {
		return nil, errors.New("bad number")
	}
	for i, p := range pieces {
		if i == 0 && strings.HasPrefix(p, "-") {
			p = p[1:]
		}
		if p == "" {
			return nil, errors.New("missing digits")
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return nil, errors.New("non-decimal digit")
			}
		}
	}
	top, ok := new(big.Int).SetString(pieces[0], 10)
	if !ok {
		return nil, errors.New("invalid numerator")
	}
	den := big.NewInt(1)
	if len(pieces) == 2 {
		den, ok = new(big.Int).SetString(pieces[1], 10)
		if !ok || den.Sign() <= 0 {
			return nil, errors.New("invalid denominator")
		}
	}
	return new(big.Rat).SetFrac(top, den), nil
}
func nameOK(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z') {
			return false
		}
	}
	return true
}
