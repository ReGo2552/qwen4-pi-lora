package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func filmNotch(source string) string {
	a := numbers(source)
	if len(a) < 1 || a[0] < 1 {
		return "invalid"
	}
	end := a[0]
	cuts := map[int]bool{0: true, end: true}
	for _, x := range a[1:] {
		if x > 0 && x < end {
			cuts[x] = true
		}
	}
	v := []int{}
	for x := range cuts {
		v = append(v, x)
	}
	sort.Ints(v)
	long, count := 0, 0
	for i := 1; i < len(v); i++ {
		size := v[i] - v[i-1]
		if size > long {
			long = size
			count = 1
		} else if size == long {
			count = 1
		}
	}
	return fmt.Sprintf("%d:%d", long, count)
}

func numbers(text string) []int {
	vals := []int{}
	for _, s := range strings.Fields(text) {
		n, err := strconv.Atoi(s)
		if err == nil {
			vals = append(vals, n)
		}
	}
	return vals
}
