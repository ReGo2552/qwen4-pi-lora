package main

import (
	"errors"
)

func (ix *index) expression(p *parser, min int) (set, error) {
	a, e := ix.atom(p)
	if e != nil {
		return nil, e
	}
	prec := map[string]int{"|": 1, "&": 2, "\\": 2}
	for p.at < len(p.t) {
		op := p.t[p.at]
		level := prec[op]
		if level < min {
			break
		}
		p.at++
		b, err := ix.expression(p, level)
		if err != nil {
			return nil, err
		}
		a = combine(a, b, op)
	}
	return a, nil
}
func (ix *index) parse(s string) (set, error) {
	tok, e := tokenize(s)
	if e != nil {
		return nil, e
	}
	p := parser{t: tok}
	out, e := ix.expression(&p, 1)
	if e != nil {
		return nil, e
	}
	if p.at != len(tok) {
		return nil, errors.New("trailing selector")
	}
	return out, nil
}
func Solve(in Input) (Output, error) {
	ix := index{in, set{}, map[string]set{}, map[string]bool{}}
	for _, d := range in.Docs {
		if !validName(d.ID) || ix.all[d.ID] {
			return nil, errors.New("duplicate or invalid id")
		}
		ix.all[d.ID] = true
		for _, t := range d.Tags {
			if !validName(t) {
				return nil, errors.New("bad tag")
			}
		}
	}
	out := [][]string{}
	for _, q := range in.Queries {
		v, e := ix.parse(q)
		if e != nil {
			return nil, e
		}
		items := []string{}
		for _, d := range in.Docs {
			if v[d.ID] {
				items = append(items, d.ID)
			}
		}
		out = append(out, items)
	}
	return out, nil
}
