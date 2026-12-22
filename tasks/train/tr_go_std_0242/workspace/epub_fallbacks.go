package epubfallbacks

import (
	"encoding/json"
	"fmt"
	"strings"
)

// EpubFallbacks is the entry point used by the local smoke tests.
func EpubFallbacks(raw string) (string, error) {

	type item struct{ ID, Type, Href, Fallback string }
	var v struct {
		Manifest  []item
		Spine     []struct{ ID, Linear string }
		Supported []string
	}
	if e := json.Unmarshal([]byte(raw), &v); e != nil {
		return "", e
	}
	m := map[string]item{}
	for _, it := range v.Manifest {
		if it.ID == "" || it.Href == "" {
			return "", fmt.Errorf("bad manifest")
		}
		if _, dup := m[it.ID]; dup {
			return "", fmt.Errorf("duplicate id")
		}
		m[it.ID] = it
	}
	types := map[string]bool{}
	for _, s := range v.Supported {
		types[s] = true
	}
	var out []string
	seen := map[string]bool{}
	for _, r := range v.Spine {
		if r.Linear == "no" {
			continue
		}
		if r.Linear != "" && r.Linear != "yes" {
			return "", fmt.Errorf("invalid linear flag")
		}
		delete(seen, "")
		for k := r.ID; ; {
			it, ok := m[k]
			if !ok || seen[k] {
				return "", fmt.Errorf("unresolvable manifest path")
			}
			seen[k] = true
			if types[it.Type] {
				out = append(out, it.Href)
				break
			}
			k = it.Fallback
		}
	}
	return strings.Join(out, "\n"), nil
}
