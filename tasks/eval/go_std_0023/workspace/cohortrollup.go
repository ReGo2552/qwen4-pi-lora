package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

type Group struct {
	ID     string
	Parent string
	Count  int64
}

func totals(nodes map[string]Group, children map[string][]string) (map[string]int64, error) {
	state := map[string]uint8{}
	result := map[string]int64{}
	var visit func(string) (int64, error)
	visit = func(id string) (int64, error) {
		if state[id] == 1 {
			return 0, fmt.Errorf("cycle at %q", id)
		}
		if state[id] == 2 {
			return result[id], nil
		}
		state[id] = 1
		sum := nodes[id].Count
		for _, child := range children[id] {
			_, e := visit(child)
			if e != nil {
				return 0, e
			}
			sum += nodes[child].Count
		}
		state[id] = 2
		result[id] = sum
		return sum, nil
	}
	for id := range nodes {
		if _, e := visit(id); e != nil {
			return nil, e
		}
	}
	return result, nil
}
func RollUpGroups(in io.Reader, out io.Writer) error {
	var rows []Group
	if e := json.NewDecoder(in).Decode(&rows); e != nil {
		return e
	}
	nodes := map[string]Group{}
	children := map[string][]string{}
	var ids []string
	for _, r := range rows {
		_, exists := nodes[r.ID]
		if r.ID == "" || exists || r.Count < 0 {
			return fmt.Errorf("invalid group")
		}
		nodes[r.ID] = r
		ids = append(ids, r.ID)
	}
	for _, r := range rows {
		if r.Parent != "" {
			if _, ok := nodes[r.Parent]; !ok {
				return fmt.Errorf("missing parent")
			}
			children[r.Parent] = append(children[r.Parent], r.ID)
		}
	}
	sums, e := totals(nodes, children)
	if e != nil {
		return e
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, e := fmt.Fprintf(out, "%s\t%d\n", id, sums[id]); e != nil {
			return e
		}
	}
	return nil
}
