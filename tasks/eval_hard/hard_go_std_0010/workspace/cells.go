package main

import (
	"errors"
	"strconv"
	"strings"
)

type book struct {
	cells  map[string]string
	cached map[string]int64
	active map[string]bool
}

func (b *book) cell(k string) (int64, error) {
	if b.active[k] {
		return 0, errors.New("formula cycle")
	}
	if v, ok := b.cached[k]; ok {
		return v, nil
	}
	raw, ok := b.cells[k]
	if !ok {
		return 0, nil
	}
	b.active[k] = true
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "=") {
		v, e := strconv.ParseInt(raw, 10, 64)
		return v, e
	}
	p := parser{s: raw[1:]}
	n, e := p.expr()
	if e != nil {
		return 0, e
	}
	p.spaces()
	if p.i != len(p.s) {
		return 0, errors.New("trailing formula")
	}
	v, e := b.eval(n)
	if e == nil {
		b.cached[k] = v
	}
	return v, e
}
