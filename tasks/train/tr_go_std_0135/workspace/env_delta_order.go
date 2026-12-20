package envdeltaorder

import (
	"fmt"
	"strings"
)

func MergeEnv(base, changes []string, fold bool) ([]string, error) {
	var order []string
	values := map[string]string{}
	apply := func(item string, patch bool) error {
		k, _, set := strings.Cut(item, "=")
		if k == "" || !set && !patch {
			return fmt.Errorf("invalid assignment")
		}
		id := k
		if fold {
			id = strings.ToLower(k)
		}
		if !set {
			if _, ok := values[id]; ok {
				delete(values, id)
				for i, v := range order {
					if v == k {
						order = append(order[:i], order[i+1:]...)
						break
					}
				}
			}
			return nil
		}
		if _, ok := values[id]; !ok {
			order = append(order, id)
		}
		values[id] = item
		return nil
	}
	for _, a := range base {
		if e := apply(a, false); e != nil {
			return nil, e
		}
	}
	for _, a := range changes {
		if e := apply(a, true); e != nil {
			return nil, e
		}
	}
	out := make([]string, 0, len(order))
	for _, id := range order {
		out = append(out, values[id])
	}
	return out, nil
}
