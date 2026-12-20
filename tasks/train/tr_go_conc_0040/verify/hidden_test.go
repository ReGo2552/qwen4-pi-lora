package dryrelease

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Ceramic) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{3}, 1, []int{}, []int{1}}, {[]int{3}, 2, []int{}, []int{1}}, {[]int{3}, 3, []int{1}, []int{}}, {[]int{3}, 5, []int{1}, []int{}}, {[]int{3}, 8, []int{1}, []int{}}, {[]int{2, 3}, 1, []int{}, []int{1, 2}}, {[]int{2, 3}, 2, []int{1}, []int{2}}, {[]int{2, 3}, 3, []int{1, 2}, []int{}}, {[]int{2, 3}, 5, []int{1, 2}, []int{}}, {[]int{2, 3}, 8, []int{1, 2}, []int{}}, {[]int{1, 0, 2, 5}, 1, []int{1, 2}, []int{3, 4}}, {[]int{1, 0, 2, 5}, 2, []int{1, 2, 3}, []int{4}}, {[]int{1, 0, 2, 5}, 3, []int{1, 2, 3}, []int{4}}, {[]int{1, 0, 2, 5}, 5, []int{1, 2, 3, 4}, []int{}}, {[]int{1, 0, 2, 5}, 8, []int{1, 2, 3, 4}, []int{}}, {[]int{1, 4, 0, 4, 7, 6, 3}, 1, []int{1, 3}, []int{2, 4, 5, 6, 7}}, {[]int{1, 4, 0, 4, 7, 6, 3}, 2, []int{1, 3}, []int{2, 4, 5, 6, 7}}, {[]int{1, 4, 0, 4, 7, 6, 3}, 3, []int{1, 3, 7}, []int{2, 4, 5, 6}}, {[]int{1, 4, 0, 4, 7, 6, 3}, 5, []int{1, 2, 3, 4, 7}, []int{5, 6}}, {[]int{1, 4, 0, 4, 7, 6, 3}, 8, []int{1, 2, 3, 4, 5, 6, 7}, []int{}}, {[]int{4, 7, 1, 6, 3, 7, 5, 5, 5}, 1, []int{3}, []int{1, 2, 4, 5, 6, 7, 8, 9}}, {[]int{4, 7, 1, 6, 3, 7, 5, 5, 5}, 2, []int{3}, []int{1, 2, 4, 5, 6, 7, 8, 9}}, {[]int{4, 7, 1, 6, 3, 7, 5, 5, 5}, 3, []int{3, 5}, []int{1, 2, 4, 6, 7, 8, 9}}, {[]int{4, 7, 1, 6, 3, 7, 5, 5, 5}, 5, []int{1, 3, 5, 7, 8, 9}, []int{2, 4, 6}}, {[]int{4, 7, 1, 6, 3, 7, 5, 5, 5}, 8, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, []int{}}, {[]int{0, 7, 0, 0, 0, 4, 2, 3, 5, 7, 7, 4, 7, 6, 1}, 1, []int{1, 3, 4, 5, 15}, []int{2, 6, 7, 8, 9, 10, 11, 12, 13, 14}}, {[]int{0, 7, 0, 0, 0, 4, 2, 3, 5, 7, 7, 4, 7, 6, 1}, 2, []int{1, 3, 4, 5, 7, 15}, []int{2, 6, 8, 9, 10, 11, 12, 13, 14}}, {[]int{0, 7, 0, 0, 0, 4, 2, 3, 5, 7, 7, 4, 7, 6, 1}, 3, []int{1, 3, 4, 5, 7, 8, 15}, []int{2, 6, 9, 10, 11, 12, 13, 14}}, {[]int{0, 7, 0, 0, 0, 4, 2, 3, 5, 7, 7, 4, 7, 6, 1}, 5, []int{1, 3, 4, 5, 6, 7, 8, 9, 12, 15}, []int{2, 10, 11, 13, 14}}, {[]int{0, 7, 0, 0, 0, 4, 2, 3, 5, 7, 7, 4, 7, 6, 1}, 8, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, []int{}}} {
		var m Rack
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Unload(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Rack
	for _, v := range []int{2, 5, 3, 7, 3, 0, 3, 7, 4, 0, 6, 1, 4, 4, 1, 4, 6, 1, 6, 3, 2, 7, 7, 4, 6, 1, 6, 2, 0} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Unload(3))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{1, 3, 5, 6, 7, 10, 12, 15, 18, 20, 21, 26, 28, 29}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{2, 4, 8, 9, 11, 13, 14, 16, 17, 19, 22, 23, 24, 25, 27}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
