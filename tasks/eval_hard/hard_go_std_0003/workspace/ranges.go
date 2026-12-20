package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func decimal(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, e := strconv.Atoi(s)
	return n, e == nil
}

func parseRanges(raw string, size int) ([]interval, bool) {
	if !strings.HasPrefix(raw, "bytes=") {
		return nil, false
	}
	all := []interval{}
	for _, piece := range strings.Split(raw[len("bytes="):], ",") {
		a, b, ok := strings.Cut(strings.TrimSpace(piece), "-")
		if !ok || a == "" && b == "" {
			return nil, false
		}
		lo, hi := 0, size-1
		if a == "" {
			n, ok := decimal(b)
			if !ok {
				return nil, false
			}
			lo = n
			if lo < 0 {
				lo = 0
			}
		} else {
			first, ok := decimal(a)
			if !ok {
				return nil, false
			}
			lo = first
			if b != "" {
				last, ok := decimal(b)
				if !ok || last < lo {
					return nil, false
				}
				if last < hi {
					hi = last
				}
			}
		}
		if lo <= hi {
			all = append(all, interval{lo, hi})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].lo < all[j].lo })
	merged := []interval{}
	for _, r := range all {
		n := len(merged)
		if n == 0 || r.lo > merged[n-1].hi {
			merged = append(merged, r)
		} else if r.hi > merged[n-1].hi {
			merged[n-1].hi = r.hi
		}
	}
	return merged, true
}

func rangeLabel(r interval, n int) string { return fmt.Sprintf("bytes %d-%d/%d", r.lo, r.hi, n) }
