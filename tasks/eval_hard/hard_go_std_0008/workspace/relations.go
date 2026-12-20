package main

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
)

func inventory(links []Link) (map[string][]edge, error) {
	g := map[string][]edge{}
	for _, l := range links {
		v, e := number(l.Factor)
		if e != nil || v.Sign() <= 0 || !nameOK(l.Left) || !nameOK(l.Right) {
			return nil, errors.New("bad link")
		}
		g[l.Left] = append(g[l.Left], edge{l.Right, v})
		g[l.Right] = append(g[l.Right], edge{l.Left, new(big.Rat).Set(v)})
	}
	return g, nil
}
func chart(g map[string][]edge) (map[string]coordinate, error) {
	nodes := []string{}
	for k := range g {
		nodes = append(nodes, k)
	}
	sort.Strings(nodes)
	mapped := map[string]coordinate{}
	for _, root := range nodes {
		if _, ok := mapped[root]; ok {
			continue
		}
		queue := []string{root}
		mapped[root] = coordinate{root, big.NewRat(1, 1)}
		for len(queue) > 0 {
			v := queue[0]
			queue = queue[1:]
			for _, e := range g[v] {
				next := new(big.Rat).Mul(mapped[v].value, e.factor)
				if old, ok := mapped[e.name]; ok {
					if old.value.Cmp(next) != 0 && v == e.name {
						return nil, fmt.Errorf("conflicting link %s to %s", v, e.name)
					}
				} else {
					mapped[e.name] = coordinate{root, next}
					queue = append(queue, e.name)
				}
			}
		}
	}
	return mapped, nil
}
