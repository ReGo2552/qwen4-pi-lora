package pickstride

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"testing"
)

func hiddenIDs(rows []Bead) []int {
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
	}{{[]int{}, 1, []int{}, []int{}}, {[]int{}, 2, []int{}, []int{}}, {[]int{}, 3, []int{}, []int{}}, {[]int{}, 5, []int{}, []int{}}, {[]int{}, 8, []int{}, []int{}}, {[]int{5}, 1, []int{1}, []int{}}, {[]int{5}, 2, []int{}, []int{1}}, {[]int{5}, 3, []int{}, []int{1}}, {[]int{5}, 5, []int{}, []int{1}}, {[]int{5}, 8, []int{}, []int{1}}, {[]int{7, 4}, 1, []int{1, 2}, []int{}}, {[]int{7, 4}, 2, []int{2}, []int{1}}, {[]int{7, 4}, 3, []int{}, []int{1, 2}}, {[]int{7, 4}, 5, []int{}, []int{1, 2}}, {[]int{7, 4}, 8, []int{}, []int{1, 2}}, {[]int{2, 6, 2, 0}, 1, []int{1, 2, 3, 4}, []int{}}, {[]int{2, 6, 2, 0}, 2, []int{2, 4}, []int{1, 3}}, {[]int{2, 6, 2, 0}, 3, []int{3}, []int{1, 2, 4}}, {[]int{2, 6, 2, 0}, 5, []int{}, []int{1, 2, 3, 4}}, {[]int{2, 6, 2, 0}, 8, []int{}, []int{1, 2, 3, 4}}, {[]int{3, 0, 2, 6, 7, 0, 2}, 1, []int{1, 2, 3, 4, 5, 6, 7}, []int{}}, {[]int{3, 0, 2, 6, 7, 0, 2}, 2, []int{2, 4, 6}, []int{1, 3, 5, 7}}, {[]int{3, 0, 2, 6, 7, 0, 2}, 3, []int{3, 6}, []int{1, 2, 4, 5, 7}}, {[]int{3, 0, 2, 6, 7, 0, 2}, 5, []int{5}, []int{1, 2, 3, 4, 6, 7}}, {[]int{3, 0, 2, 6, 7, 0, 2}, 8, []int{}, []int{1, 2, 3, 4, 5, 6, 7}}, {[]int{6, 1, 2, 1, 6, 2, 5, 5, 5}, 1, []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, []int{}}, {[]int{6, 1, 2, 1, 6, 2, 5, 5, 5}, 2, []int{2, 4, 6, 8}, []int{1, 3, 5, 7, 9}}, {[]int{6, 1, 2, 1, 6, 2, 5, 5, 5}, 3, []int{3, 6, 9}, []int{1, 2, 4, 5, 7, 8}}, {[]int{6, 1, 2, 1, 6, 2, 5, 5, 5}, 5, []int{5}, []int{1, 2, 3, 4, 6, 7, 8, 9}}, {[]int{6, 1, 2, 1, 6, 2, 5, 5, 5}, 8, []int{8}, []int{1, 2, 3, 4, 5, 6, 7, 9}}, {[]int{4, 4, 6, 5, 0, 5, 1, 4, 6, 5, 7, 4, 6, 1, 0}, 1, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, []int{}}, {[]int{4, 4, 6, 5, 0, 5, 1, 4, 6, 5, 7, 4, 6, 1, 0}, 2, []int{2, 4, 6, 8, 10, 12, 14}, []int{1, 3, 5, 7, 9, 11, 13, 15}}, {[]int{4, 4, 6, 5, 0, 5, 1, 4, 6, 5, 7, 4, 6, 1, 0}, 3, []int{3, 6, 9, 12, 15}, []int{1, 2, 4, 5, 7, 8, 10, 11, 13, 14}}, {[]int{4, 4, 6, 5, 0, 5, 1, 4, 6, 5, 7, 4, 6, 1, 0}, 5, []int{5, 10, 15}, []int{1, 2, 3, 4, 6, 7, 8, 9, 11, 12, 13, 14}}, {[]int{4, 4, 6, 5, 0, 5, 1, 4, 6, 5, 7, 4, 6, 1, 0}, 8, []int{8}, []int{1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15}}} {
		var m Carousel
		for _, v := range c.in {
			m.Post(v)
		}
		got, rest := hiddenIDs(m.Sample(c.n)), hiddenIDs(m.Pending())
		if !slices.Equal(got, c.out) || !slices.Equal(rest, c.rest) {
			t.Fatalf("input=%v parameter=%d got %v/%v want %v/%v", c.in, c.n, got, rest, c.out, c.rest)
		}
	}
}
func TestConcurrentClaimsHaveSerialEquivalent(t *testing.T) {
	var m Carousel
	for _, v := range []int{1, 4, 5, 1, 0, 2, 6, 2, 7, 4, 7, 4, 0, 0, 4, 7, 0, 5, 1, 7, 1, 2, 2, 5, 0, 1, 0, 0, 5, 2, 1} {
		m.Post(v)
	}
	start := make(chan struct{})
	outputs := make(chan string, 11)
	var wg sync.WaitGroup
	for i := 0; i < 11; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outputs <- fmt.Sprint(hiddenIDs(m.Sample(3))) }()
	}
	close(start)
	wg.Wait()
	close(outputs)
	var actual, want []string
	for s := range outputs {
		actual = append(actual, s)
	}
	for _, s := range [][]int{[]int{3, 6, 9, 12, 15, 18, 21, 24, 27, 30}, []int{4, 8, 13, 17, 22, 26, 31}, []int{5, 11, 19, 25}, []int{7, 16, 28}, []int{10, 23}, []int{14}, []int{20}, []int{29}, []int{}, []int{}, []int{}} {
		want = append(want, fmt.Sprint(s))
	}
	sort.Strings(actual)
	sort.Strings(want)
	if !slices.Equal(actual, want) || !slices.Equal(hiddenIDs(m.Pending()), []int{1, 2}) {
		t.Fatalf("concurrent batches: %v, remaining: %v", actual, m.Pending())
	}
}
