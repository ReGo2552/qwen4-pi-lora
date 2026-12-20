package chargeboat

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Crate) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{7}, 1, []int{}, []int{1}}, {[]int{7}, 2, []int{}, []int{1}}, {[]int{7}, 3, []int{}, []int{1}}, {[]int{7}, 5, []int{}, []int{1}}, {[]int{7}, 8, []int{1}, []int{}}, {[]int{4, 6}, 1, []int{}, []int{1, 2}}, {[]int{4, 6}, 2, []int{}, []int{1, 2}}, {[]int{4, 6}, 3, []int{}, []int{1, 2}}, {[]int{4, 6}, 5, []int{1}, []int{2}}, {[]int{4, 6}, 8, []int{1}, []int{2}}, {[]int{3, 6, 1, 5}, 1, []int{}, []int{1, 2, 3, 4}}, {[]int{3, 6, 1, 5}, 2, []int{}, []int{1, 2, 3, 4}}, {[]int{3, 6, 1, 5}, 3, []int{1}, []int{2, 3, 4}}, {[]int{3, 6, 1, 5}, 5, []int{1}, []int{2, 3, 4}}, {[]int{3, 6, 1, 5}, 8, []int{1}, []int{2, 3, 4}}, {[]int{1, 6, 5, 6, 0, 3, 5}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{1, 6, 5, 6, 0, 3, 5}, 2, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{1, 6, 5, 6, 0, 3, 5}, 3, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{1, 6, 5, 6, 0, 3, 5}, 5, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{1, 6, 5, 6, 0, 3, 5}, 8, []int{1, 2}, []int{3, 4, 5, 6, 7}}, {[]int{2, 7, 1, 5, 2, 3, 4, 4, 0}, 1, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{2, 7, 1, 5, 2, 3, 4, 4, 0}, 2, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{2, 7, 1, 5, 2, 3, 4, 4, 0}, 3, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{2, 7, 1, 5, 2, 3, 4, 4, 0}, 5, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{2, 7, 1, 5, 2, 3, 4, 4, 0}, 8, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{4, 3, 5, 5, 7, 3, 3, 1, 2, 7, 7, 5, 6, 3, 7}, 1, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{4, 3, 5, 5, 7, 3, 3, 1, 2, 7, 7, 5, 6, 3, 7}, 2, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{4, 3, 5, 5, 7, 3, 3, 1, 2, 7, 7, 5, 6, 3, 7}, 3, []int{}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{4, 3, 5, 5, 7, 3, 3, 1, 2, 7, 7, 5, 6, 3, 7}, 5, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{4, 3, 5, 5, 7, 3, 3, 1, 2, 7, 7, 5, 6, 3, 7}, 8, []int{1, 2}, []int{3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}} {
		var m Barge
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Load(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Barge
	for _, v := range []int{1, 3, 1, 4, 0, 4, 1, 3, 6, 4, 5, 4, 3, 0, 2, 6, 6, 4, 2, 2, 2, 3, 3, 1, 5, 3, 1, 5, 7} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Load(4))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{1, 2}, []int{3}, []int{4, 5}, []int{6}, []int{7, 8}, []int{}, []int{}, []int{}, []int{}, []int{}, []int{}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
