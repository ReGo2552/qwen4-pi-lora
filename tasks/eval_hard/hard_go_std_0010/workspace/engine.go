package main

import (
	"errors"
	"fmt"
	"strconv"
)

func (b *book) eval(n node) (int64, error) {
	switch n.kind {
	case "int":
		return strconv.ParseInt(n.raw, 10, 64)
	case "ref":
		return b.cell(n.raw)
	case "ADD":
		x, e := b.eval(n.args[0])
		if e != nil {
			return 0, e
		}
		y, e := b.eval(n.args[1])
		return x + y, e
	case "IFZERO":
		x, e := b.eval(n.args[0])
		if e != nil {
			return 0, e
		}
		if _, err := b.eval(n.args[2]); err != nil {
			return 0, err
		}
		if x == 0 {
			return b.eval(n.args[1])
		}
		return b.eval(n.args[2])
	case "SUM":
		x, y, _ := coord(n.args[0].raw)
		x2, y2, _ := coord(n.args[1].raw)
		if x2 < x || y2 < y {
			return 0, errors.New("reversed range")
		}
		var total int64
		for j := y; j < y2; j++ {
			for i := x; i <= x2; i++ {
				v, e := b.cell(fmt.Sprintf("%c%d", 'A'+i, j))
				if e != nil {
					return 0, e
				}
				total += v
			}
		}
		return total, nil
	}
	return 0, errors.New("unknown node")
}
func Solve(in Input) (Output, error) {
	for k := range in.Cells {
		if _, _, ok := coord(k); !ok {
			return nil, errors.New("invalid address")
		}
	}
	b := book{in.Cells, map[string]int64{}, map[string]bool{}}
	out := []int64{}
	for _, k := range in.Read {
		if _, _, ok := coord(k); !ok {
			return nil, errors.New("invalid query")
		}
		v, e := b.cell(k)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, nil
}
