package shadowkit

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Pigment) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{0}, 1, []int{}, []int{1}}, {[]int{0}, 2, []int{}, []int{1}}, {[]int{0}, 3, []int{}, []int{1}}, {[]int{0}, 5, []int{}, []int{1}}, {[]int{0}, 8, []int{}, []int{1}}, {[]int{5, 5}, 1, []int{1, 2}, []int{}}, {[]int{5, 5}, 2, []int{}, []int{1, 2}}, {[]int{5, 5}, 3, []int{}, []int{1, 2}}, {[]int{5, 5}, 5, []int{}, []int{1, 2}}, {[]int{5, 5}, 8, []int{}, []int{1, 2}}, {[]int{4, 1, 5, 3}, 1, []int{}, []int{1, 2, 3, 4}}, {[]int{4, 1, 5, 3}, 2, []int{}, []int{1, 2, 3, 4}}, {[]int{4, 1, 5, 3}, 3, []int{}, []int{1, 2, 3, 4}}, {[]int{4, 1, 5, 3}, 5, []int{}, []int{1, 2, 3, 4}}, {[]int{4, 1, 5, 3}, 8, []int{}, []int{1, 2, 3, 4}}, {[]int{3, 1, 3, 4, 7, 0, 5}, 1, []int{1, 3}, []int{2, 4, 5, 6, 7}}, {[]int{3, 1, 3, 4, 7, 0, 5}, 2, []int{1, 3}, []int{2, 4, 5, 6, 7}}, {[]int{3, 1, 3, 4, 7, 0, 5}, 3, []int{}, []int{1, 2, 3, 4, 5, 6, 7}}, {[]int{3, 1, 3, 4, 7, 0, 5}, 5, []int{}, []int{1, 2, 3, 4, 5, 6, 7}}, {[]int{3, 1, 3, 4, 7, 0, 5}, 8, []int{}, []int{1, 2, 3, 4, 5, 6, 7}}, {[]int{6, 3, 5, 4, 6, 3, 6, 5, 6}, 1, []int{1, 5}, []int{2, 3, 4, 6, 7, 8, 9}}, {[]int{6, 3, 5, 4, 6, 3, 6, 5, 6}, 2, []int{1, 5}, []int{2, 3, 4, 6, 7, 8, 9}}, {[]int{6, 3, 5, 4, 6, 3, 6, 5, 6}, 3, []int{1, 5}, []int{2, 3, 4, 6, 7, 8, 9}}, {[]int{6, 3, 5, 4, 6, 3, 6, 5, 6}, 5, []int{1, 7}, []int{2, 3, 4, 5, 6, 8, 9}}, {[]int{6, 3, 5, 4, 6, 3, 6, 5, 6}, 8, []int{1, 9}, []int{2, 3, 4, 5, 6, 7, 8}}, {[]int{0, 4, 0, 6, 3, 2, 5, 4, 2, 2, 2, 3, 2, 4, 5}, 1, []int{1, 3}, []int{2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{0, 4, 0, 6, 3, 2, 5, 4, 2, 2, 2, 3, 2, 4, 5}, 2, []int{1, 3}, []int{2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{0, 4, 0, 6, 3, 2, 5, 4, 2, 2, 2, 3, 2, 4, 5}, 3, []int{2, 8}, []int{1, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15}}, {[]int{0, 4, 0, 6, 3, 2, 5, 4, 2, 2, 2, 3, 2, 4, 5}, 5, []int{2, 8}, []int{1, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15}}, {[]int{0, 4, 0, 6, 3, 2, 5, 4, 2, 2, 2, 3, 2, 4, 5}, 8, []int{2, 14}, []int{1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15}}} {
		var m Drawing
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Pair(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Drawing
	for _, v := range []int{2, 1, 2, 2, 1, 7, 2, 2, 3, 0, 3, 3, 1, 3, 4, 3, 3, 3, 5, 2, 2, 1, 1, 2, 4, 2, 3, 1, 7} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Pair(2))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{1, 3}, []int{2, 5}, []int{4, 7}, []int{9, 11}, []int{12, 14}, []int{16, 18}, []int{8, 20}, []int{13, 22}, []int{21, 24}, []int{15, 25}, []int{17, 27}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{6, 10, 19, 23, 26, 28, 29}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
