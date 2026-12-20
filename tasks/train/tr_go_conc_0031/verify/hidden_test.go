package weavepick

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Strip) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{7}, 1, []int{1}, []int{}}, {[]int{7}, 2, []int{1}, []int{}}, {[]int{7}, 3, []int{1}, []int{}}, {[]int{7}, 5, []int{1}, []int{}}, {[]int{7}, 8, []int{1}, []int{}}, {[]int{5, 7}, 1, []int{1}, []int{2}}, {[]int{5, 7}, 2, []int{1, 2}, []int{}}, {[]int{5, 7}, 3, []int{1, 2}, []int{}}, {[]int{5, 7}, 5, []int{1, 2}, []int{}}, {[]int{5, 7}, 8, []int{1, 2}, []int{}}, {[]int{1, 4, 6, 2}, 1, []int{1}, []int{2, 3, 4}}, {[]int{1, 4, 6, 2}, 2, []int{1, 2}, []int{3, 4}}, {[]int{1, 4, 6, 2}, 3, []int{1, 2, 3}, []int{4}}, {[]int{1, 4, 6, 2}, 5, []int{1, 2, 3, 4}, []int{}}, {[]int{1, 4, 6, 2}, 8, []int{1, 2, 3, 4}, []int{}}, {[]int{1, 5, 0, 1, 3, 7, 4}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{1, 5, 0, 1, 3, 7, 4}, 2, []int{1, 2}, []int{3, 4, 5, 6, 7}}, {[]int{1, 5, 0, 1, 3, 7, 4}, 3, []int{1, 2, 3}, []int{4, 5, 6, 7}}, {[]int{1, 5, 0, 1, 3, 7, 4}, 5, []int{1, 2, 3, 5, 6}, []int{4, 7}}, {[]int{1, 5, 0, 1, 3, 7, 4}, 8, []int{1, 2, 3, 5, 6, 7}, []int{4}}, {[]int{3, 2, 6, 4, 7, 5, 4, 1, 2}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{3, 2, 6, 4, 7, 5, 4, 1, 2}, 2, []int{1, 2}, []int{3, 4, 5, 6, 7, 8, 9}}, {[]int{3, 2, 6, 4, 7, 5, 4, 1, 2}, 3, []int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9}}, {[]int{3, 2, 6, 4, 7, 5, 4, 1, 2}, 5, []int{1, 2, 3, 4, 5}, []int{6, 7, 8, 9}}, {[]int{3, 2, 6, 4, 7, 5, 4, 1, 2}, 8, []int{1, 2, 3, 4, 5, 6, 8}, []int{7, 9}}, {[]int{1, 3, 2, 0, 6, 2, 2, 0, 3, 1, 1, 1, 4, 4, 0}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{1, 3, 2, 0, 6, 2, 2, 0, 3, 1, 1, 1, 4, 4, 0}, 2, []int{1, 2}, []int{3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{1, 3, 2, 0, 6, 2, 2, 0, 3, 1, 1, 1, 4, 4, 0}, 3, []int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{1, 3, 2, 0, 6, 2, 2, 0, 3, 1, 1, 1, 4, 4, 0}, 5, []int{1, 2, 3, 4, 5}, []int{6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{1, 3, 2, 0, 6, 2, 2, 0, 3, 1, 1, 1, 4, 4, 0}, 8, []int{1, 2, 3, 4, 5, 13}, []int{6, 7, 8, 9, 10, 11, 12, 14, 15}}} {
		var m Loom
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Choose(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Loom
	for _, v := range []int{5, 5, 6, 7, 6, 4, 2, 7, 6, 7, 5, 6, 4, 3, 7, 6, 6, 4, 2, 4, 2, 7, 0, 3, 2, 0, 2, 7, 3} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Choose(3))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{1, 3, 4}, []int{2, 5, 6}, []int{7, 8, 9}, []int{10, 11, 12}, []int{13, 14, 15}, []int{16, 18, 19}, []int{17, 20, 21}, []int{22, 23, 24}, []int{25, 26, 28}, []int{27, 29}, []int{}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
