package main

import (
	"fmt"
	"sort"
)

func Solve(in Input) (Output, error) {
	state := newStock()
	for _, batch := range in.Batches {
		draft := state.copy()
		var e error
		for _, op := range batch.Ops {
			if e = draft.step(op); e != nil {
				break
			}
		}
		if e != nil {
			if batch.Optional {
				continue
			}
			return Output{}, e
		}
		state = draft
	}
	stores := []string{}
	for k := range state.box {
		stores = append(stores, k)
	}
	sort.Strings(stores)
	balances := []string{}
	for _, k := range stores {
		for _, l := range state.lots(k) {
			balances = append(balances, fmt.Sprintf("%s:%s:%d", k, l, state.box[k][l]))
		}
	}
	return Output{state.events, balances}, nil
}
