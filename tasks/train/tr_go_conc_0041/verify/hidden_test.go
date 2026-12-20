package combroll

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Coil) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{2}, 1, []int{1}, []int{}}, {[]int{2}, 2, []int{1}, []int{}}, {[]int{2}, 3, []int{1}, []int{}}, {[]int{2}, 5, []int{1}, []int{}}, {[]int{2}, 8, []int{1}, []int{}}, {[]int{4, 7}, 1, []int{1}, []int{2}}, {[]int{4, 7}, 2, []int{1}, []int{2}}, {[]int{4, 7}, 3, []int{1}, []int{2}}, {[]int{4, 7}, 5, []int{1}, []int{2}}, {[]int{4, 7}, 8, []int{1}, []int{2}}, {[]int{0, 5, 0, 7}, 1, []int{1}, []int{2, 3, 4}}, {[]int{0, 5, 0, 7}, 2, []int{1, 3}, []int{2, 4}}, {[]int{0, 5, 0, 7}, 3, []int{1, 3}, []int{2, 4}}, {[]int{0, 5, 0, 7}, 5, []int{1, 3}, []int{2, 4}}, {[]int{0, 5, 0, 7}, 8, []int{1, 3}, []int{2, 4}}, {[]int{7, 4, 3, 3, 2, 2, 7}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7}}, {[]int{7, 4, 3, 3, 2, 2, 7}, 2, []int{1, 7}, []int{2, 3, 4, 5, 6}}, {[]int{7, 4, 3, 3, 2, 2, 7}, 3, []int{1, 7}, []int{2, 3, 4, 5, 6}}, {[]int{7, 4, 3, 3, 2, 2, 7}, 5, []int{1, 7}, []int{2, 3, 4, 5, 6}}, {[]int{7, 4, 3, 3, 2, 2, 7}, 8, []int{1, 7}, []int{2, 3, 4, 5, 6}}, {[]int{2, 5, 2, 6, 5, 3, 7, 3, 4}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9}}, {[]int{2, 5, 2, 6, 5, 3, 7, 3, 4}, 2, []int{1, 3}, []int{2, 4, 5, 6, 7, 8, 9}}, {[]int{2, 5, 2, 6, 5, 3, 7, 3, 4}, 3, []int{1, 3}, []int{2, 4, 5, 6, 7, 8, 9}}, {[]int{2, 5, 2, 6, 5, 3, 7, 3, 4}, 5, []int{1, 3}, []int{2, 4, 5, 6, 7, 8, 9}}, {[]int{2, 5, 2, 6, 5, 3, 7, 3, 4}, 8, []int{1, 3}, []int{2, 4, 5, 6, 7, 8, 9}}, {[]int{2, 5, 1, 0, 5, 5, 7, 5, 4, 6, 6, 3, 1, 4, 2}, 1, []int{1}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}, {[]int{2, 5, 1, 0, 5, 5, 7, 5, 4, 6, 6, 3, 1, 4, 2}, 2, []int{1, 15}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}}, {[]int{2, 5, 1, 0, 5, 5, 7, 5, 4, 6, 6, 3, 1, 4, 2}, 3, []int{1, 15}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}}, {[]int{2, 5, 1, 0, 5, 5, 7, 5, 4, 6, 6, 3, 1, 4, 2}, 5, []int{1, 15}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}}, {[]int{2, 5, 1, 0, 5, 5, 7, 5, 4, 6, 6, 3, 1, 4, 2}, 8, []int{1, 15}, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}}} {
		var m Feeder
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Thread(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Feeder
	for _, v := range []int{1, 3, 2, 1, 1, 2, 4, 1, 1, 6, 3, 0, 1, 4, 4, 6, 0, 0, 3, 1, 6, 4, 6, 4, 2, 4, 7, 4, 0} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Thread(2))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{1, 4}, []int{2, 11}, []int{3, 6}, []int{5, 8}, []int{7, 14}, []int{9, 13}, []int{10, 16}, []int{12, 17}, []int{15, 22}, []int{18, 29}, []int{19}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{20, 21, 23, 24, 25, 26, 27, 28}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
