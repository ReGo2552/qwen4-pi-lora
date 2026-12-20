package splicestop

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Cut) []int {
	a := []int{}
	for _, r := range rows {
		a = append(a, r.Ticket)
	}
	return a
}
func TestReferenceSelections(t *testing.T) {
	for _, c := range []struct {
		in        []int
		n         int
		out, rest []int
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{1}, 1, []int{1}, []int{}}, {[]int{1}, 2, []int{}, []int{1}}, {[]int{1}, 3, []int{}, []int{1}}, {[]int{1}, 5, []int{}, []int{1}}, {[]int{1}, 8, []int{}, []int{1}}, {[]int{0, 7}, 1, []int{}, []int{1, 2}}, {[]int{0, 7}, 2, []int{}, []int{1, 2}}, {[]int{0, 7}, 3, []int{}, []int{1, 2}}, {[]int{0, 7}, 5, []int{}, []int{1, 2}}, {[]int{0, 7}, 8, []int{}, []int{1, 2}}, {[]int{7, 1, 3, 4}, 1, []int{1, 2}, []int{3, 4}}, {[]int{7, 1, 3, 4}, 2, []int{}, []int{1, 2, 3, 4}}, {[]int{7, 1, 3, 4}, 3, []int{1, 2, 3}, []int{4}}, {[]int{7, 1, 3, 4}, 5, []int{}, []int{1, 2, 3, 4}}, {[]int{7, 1, 3, 4}, 8, []int{}, []int{1, 2, 3, 4}}, {[]int{2, 1, 1, 5, 4, 1, 3}, 1, []int{1, 2}, []int{3, 4, 5, 6, 7}}, {[]int{2, 1, 1, 5, 4, 1, 3}, 2, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{2, 1, 1, 5, 4, 1, 3}, 3, []int{1, 2, 3, 4, 5, 6, 7}, []int{}}, {[]int{2, 1, 1, 5, 4, 1, 3}, 5, []int{1, 2, 3, 4}, []int{5, 6, 7}}, {[]int{2, 1, 1, 5, 4, 1, 3}, 8, []int{}, []int{1, 2, 3, 4, 5, 6, 7}}, {[]int{7, 6, 1, 5, 0, 1, 4, 2, 5}, 1, []int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9}}, {[]int{7, 6, 1, 5, 0, 1, 4, 2, 5}, 2, []int{1, 2, 3, 4, 5, 6, 7, 8}, []int{9}}, {[]int{7, 6, 1, 5, 0, 1, 4, 2, 5}, 3, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{7, 6, 1, 5, 0, 1, 4, 2, 5}, 5, []int{1, 2, 3, 4}, []int{5, 6, 7, 8, 9}}, {[]int{7, 6, 1, 5, 0, 1, 4, 2, 5}, 8, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{3, 0, 7, 4, 4, 6, 1, 1, 7, 1, 5, 7, 3, 7, 1}, 1, []int{1, 2, 3, 4, 5, 6, 7}, []int{8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{3, 0, 7, 4, 4, 6, 1, 1, 7, 1, 5, 7, 3, 7, 1}, 2, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{3, 0, 7, 4, 4, 6, 1, 1, 7, 1, 5, 7, 3, 7, 1}, 3, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{3, 0, 7, 4, 4, 6, 1, 1, 7, 1, 5, 7, 3, 7, 1}, 5, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, []int{12, 13, 14, 15}}, {[]int{3, 0, 7, 4, 4, 6, 1, 1, 7, 1, 5, 7, 3, 7, 1}, 8, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}} {
		var m Buffer
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Seal(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Buffer
	for _, v := range []int{1, 5, 3, 2, 3, 4, 7, 1, 7, 2, 0, 0, 1, 1, 5, 2, 2, 6, 2, 2, 7, 4, 2, 0, 7, 7, 6, 1, 7} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Seal(3))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{1, 2, 3}, []int{4, 5}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
