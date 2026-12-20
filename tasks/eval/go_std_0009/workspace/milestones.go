package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

func validName(s string) bool {
	return s != "" && len(strings.Fields(s)) == 1 && !strings.Contains(s, ":")
}
func PlanMilestones(in io.Reader, out io.Writer) error {
	prereq := map[string]map[string]bool{}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		name, tail, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || !validName(name) {
			return fmt.Errorf("bad declaration")
		}
		if _, seen := prereq[name]; seen {
			return fmt.Errorf("duplicate %s", name)
		}
		prereq[name] = map[string]bool{}
		for _, p := range strings.Fields(tail) {
			if !validName(p) {
				return fmt.Errorf("bad prerequisite")
			}
			prereq[name][p] = true
		}
	}
	if e := sc.Err(); e != nil {
		return e
	}
	for _, ps := range prereq {
		for p := range ps {
			if _, ok := prereq[p]; !ok {
				return fmt.Errorf("unknown %s", p)
			}
		}
	}
	var order []string
	for len(prereq) > 0 {
		var ready []string
		for id, ps := range prereq {
			if len(ps) == 0 {
				ready = append(ready, id)
			}
		}
		if len(ready) == 0 {
			return fmt.Errorf("cycle")
		}
		sort.Strings(ready)
		pick := ready[len(ready)-1]
		order = append(order, pick)
		delete(prereq, pick)
		for _, ps := range prereq {
			delete(ps, pick)
		}
	}
	for _, k := range order {
		if _, e := fmt.Fprintln(out, k); e != nil {
			return e
		}
	}
	return nil
}
