package main

import (
	"errors"
	"strings"
)

type set map[string]bool
type index struct {
	in      Input
	all     set
	aliases map[string]set
	active  map[string]bool
}

func combine(a, b set, mode string) set {
	if mode == "|" {
		for k := range b {
			a[k] = true
		}
		return a
	}
	for k := range a {
		keep := (mode == "&" && b[k]) || (mode == "\\" && !b[k])
		if !keep {
			delete(a, k)
		}
	}
	return a
}
func (ix *index) atom(p *parser) (set, error) {
	if p.match("!") {
		a, e := ix.atom(p)
		if e != nil {
			return nil, e
		}
		return combine(a, ix.all, "\\"), nil
	}
	if p.match("(") {
		a, e := ix.expression(p, 1)
		if e != nil {
			return nil, e
		}
		if !p.match(")") {
			return nil, errors.New("missing close")
		}
		return a, nil
	}
	if p.match("*") {
		return ix.all, nil
	}
	if p.at >= len(p.t) {
		return nil, errors.New("missing atom")
	}
	word := p.t[p.at]
	p.at++
	if strings.HasPrefix(word, "@") {
		n := word[1:]
		if v, ok := ix.aliases[n]; ok {
			return v, nil
		}
		s, ok := ix.in.Named[n]
		if !validName(n) || !ok || ix.active[n] {
			return nil, errors.New("undefined or cyclic selection")
		}
		ix.active[n] = true
		v, e := ix.parse(s)
		if e == nil {
			ix.aliases[n] = v
		}
		return v, e
	}
	typ, n, ok := strings.Cut(word, ":")
	if !ok || !validName(n) || (typ != "tag" && typ != "id") {
		return nil, errors.New("bad selector")
	}
	out := set{}
	for _, d := range ix.in.Docs {
		if typ == "id" && d.ID == n {
			out[d.ID] = true
		}
		if typ == "tag" {
			for _, t := range d.Tags {
				if t == n {
					out[d.ID] = true
				}
			}
		}
	}
	return out, nil
}
