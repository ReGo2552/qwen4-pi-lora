package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type stall struct {
	id                 string
	weight, seats, rem int64
}

func readCount(s string) (int64, error) {
	n, e := strconv.ParseInt(s, 10, 64)
	if e != nil || n < 0 || n > 10000 {
		return 0, fmt.Errorf("invalid count %q", s)
	}
	return n, nil
}
func AllocateStalls(in io.Reader, out io.Writer) error {
	s := bufio.NewScanner(in)
	if !s.Scan() {
		return fmt.Errorf("missing seats")
	}
	seats, e := readCount(strings.TrimSpace(s.Text()))
	if e != nil {
		return e
	}
	var a []stall
	var total int64
	ids := map[string]bool{}
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 || ids[f[0]] || len(a) >= 10000 {
			return fmt.Errorf("invalid group")
		}
		wt, e := readCount(f[1])
		if e != nil {
			return e
		}
		ids[f[0]] = true
		total += wt
		a = append(a, stall{id: f[0], weight: wt})
	}
	if e = s.Err(); e != nil {
		return e
	}
	if total == 0 && seats > 0 {
		return fmt.Errorf("no positive group")
	}
	if total > 0 {
		left := seats
		for k := range a {
			prod := seats * a[k].weight
			a[k].seats = prod / total
			a[k].rem = prod % total
			left -= a[k].seats
		}
		sort.SliceStable(a, func(i, j int) bool { return a[i].rem > a[j].rem })
		for k := int64(0); k < left; k++ {
			a[k].seats++
		}
	}
	sort.Slice(a, func(i, j int) bool { return a[i].id < a[j].id })
	for _, g := range a {
		if _, e = fmt.Fprintf(out, "%s\t%d\n", g.id, g.seats); e != nil {
			return e
		}
	}
	return nil
}
