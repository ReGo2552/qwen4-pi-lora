package main

import (
	"errors"
	"strconv"
	"strings"
)

type Input struct {
	Cells map[string]string
	Read  []string
}
type Output = []int64
type node struct {
	kind, raw string
	args      []node
}
type parser struct {
	s string
	i int
}

func coord(s string) (int, int, bool) {
	if len(s) < 2 || len(s) > 4 || s[0] < 'A' || s[0] > 'Z' || s[1] < '1' || s[1] > '9' {
		return 0, 0, false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, 0, false
		}
	}
	y, e := strconv.Atoi(s[1:])
	return int(s[0] - 'A'), y, e == nil && y <= 999
}
func (p *parser) spaces() {
	for p.i < len(p.s) && strings.ContainsRune(" \t\r\n", rune(p.s[p.i])) {
		p.i++
	}
}
func (p *parser) eat(c byte) bool {
	p.spaces()
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}
func (p *parser) expr() (node, error) {
	p.spaces()
	start := p.i
	for p.i < len(p.s) {
		ch := p.s[p.i]
		if !(ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-') {
			break
		}
		p.i++
	}
	if start == p.i {
		return node{}, errors.New("expected token")
	}
	raw := p.s[start:p.i]
	if _, _, ok := coord(raw); ok {
		return node{kind: "ref", raw: raw}, nil
	}
	if _, e := strconv.ParseInt(raw, 10, 64); e == nil {
		return node{kind: "int", raw: raw}, nil
	}
	arity := map[string]int{"ADD": 2, "SUM": 2, "IFZERO": 3}[raw]
	if arity == 0 || !p.eat('(') {
		return node{}, errors.New("unknown expression")
	}
	n := node{kind: raw}
	for i := 0; i < arity; i++ {
		if i > 0 {
			sep := byte(',')
			if raw == "SUM" {
				sep = ':'
			}
			if !p.eat(sep) {
				return node{}, errors.New("separator")
			}
		}
		a, e := p.expr()
		if e != nil {
			return node{}, e
		}
		if raw == "SUM" && a.kind != "ref" {
			return node{}, errors.New("range endpoints")
		}
		n.args = append(n.args, a)
	}
	if !p.eat(')') {
		return node{}, errors.New("expected close")
	}
	return n, nil
}
