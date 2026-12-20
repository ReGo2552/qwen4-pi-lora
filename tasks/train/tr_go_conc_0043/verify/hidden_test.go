package slowglaze

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Pot) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{4}, 1, []int{1}, []int{}}, {[]int{4}, 2, []int{1}, []int{}}, {[]int{4}, 3, []int{1}, []int{}}, {[]int{4}, 5, []int{1}, []int{}}, {[]int{4}, 8, []int{1}, []int{}}, {[]int{4, 5}, 1, []int{1}, []int{2}}, {[]int{4, 5}, 2, []int{1, 2}, []int{}}, {[]int{4, 5}, 3, []int{1, 2}, []int{}}, {[]int{4, 5}, 5, []int{1, 2}, []int{}}, {[]int{4, 5}, 8, []int{1, 2}, []int{}}, {[]int{3, 2, 5, 6}, 1, []int{2}, []int{1, 3, 4}}, {[]int{3, 2, 5, 6}, 2, []int{1, 2}, []int{3, 4}}, {[]int{3, 2, 5, 6}, 3, []int{1, 2, 3}, []int{4}}, {[]int{3, 2, 5, 6}, 5, []int{1, 2, 3, 4}, []int{}}, {[]int{3, 2, 5, 6}, 8, []int{1, 2, 3, 4}, []int{}}, {[]int{2, 6, 4, 6, 3, 6, 1}, 1, []int{7}, []int{1, 2, 3, 4, 5, 6}}, {[]int{2, 6, 4, 6, 3, 6, 1}, 2, []int{1, 7}, []int{2, 3, 4, 5, 6}}, {[]int{2, 6, 4, 6, 3, 6, 1}, 3, []int{1, 5, 7}, []int{2, 3, 4, 6}}, {[]int{2, 6, 4, 6, 3, 6, 1}, 5, []int{1, 2, 3, 5, 7}, []int{4, 6}}, {[]int{2, 6, 4, 6, 3, 6, 1}, 8, []int{1, 2, 3, 4, 5, 6, 7}, []int{}}, {[]int{7, 6, 0, 5, 0, 0, 6, 6, 0}, 1, []int{3}, []int{1, 2, 4, 5, 6, 7, 8, 9}}, {[]int{7, 6, 0, 5, 0, 0, 6, 6, 0}, 2, []int{3, 5}, []int{1, 2, 4, 6, 7, 8, 9}}, {[]int{7, 6, 0, 5, 0, 0, 6, 6, 0}, 3, []int{3, 5, 6}, []int{1, 2, 4, 7, 8, 9}}, {[]int{7, 6, 0, 5, 0, 0, 6, 6, 0}, 5, []int{3, 4, 5, 6, 9}, []int{1, 2, 7, 8}}, {[]int{7, 6, 0, 5, 0, 0, 6, 6, 0}, 8, []int{2, 3, 4, 5, 6, 7, 8, 9}, []int{1}}, {[]int{5, 6, 5, 2, 6, 3, 6, 6, 1, 6, 2, 6, 2, 3, 2}, 1, []int{9}, []int{1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15}}, {[]int{5, 6, 5, 2, 6, 3, 6, 6, 1, 6, 2, 6, 2, 3, 2}, 2, []int{4, 9}, []int{1, 2, 3, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15}}, {[]int{5, 6, 5, 2, 6, 3, 6, 6, 1, 6, 2, 6, 2, 3, 2}, 3, []int{4, 9, 11}, []int{1, 2, 3, 5, 6, 7, 8, 10, 12, 13, 14, 15}}, {[]int{5, 6, 5, 2, 6, 3, 6, 6, 1, 6, 2, 6, 2, 3, 2}, 5, []int{4, 9, 11, 13, 15}, []int{1, 2, 3, 5, 6, 7, 8, 10, 12, 14}}, {[]int{5, 6, 5, 2, 6, 3, 6, 6, 1, 6, 2, 6, 2, 3, 2}, 8, []int{1, 4, 6, 9, 11, 13, 14, 15}, []int{2, 3, 5, 7, 8, 10, 12}}} {
		var m Table
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Prioritize(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Table
	for _, v := range []int{4, 1, 1, 2, 1, 4, 2, 3, 7, 3, 4, 5, 7, 4, 5, 4, 2, 0, 1, 1, 3, 2, 2, 4, 1, 5, 5, 6, 4} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Prioritize(2))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{2, 18}, []int{3, 5}, []int{19, 20}, []int{4, 25}, []int{7, 17}, []int{22, 23}, []int{8, 10}, []int{1, 21}, []int{6, 11}, []int{14, 16}, []int{24, 29}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{9, 12, 13, 15, 26, 27, 28}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
