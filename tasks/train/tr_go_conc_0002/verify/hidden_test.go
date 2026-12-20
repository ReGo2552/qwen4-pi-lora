package direction

import (
	"context"
	"math/rand"
	"slices"
	"testing"
	"time"
)

func reference(x []int) int {
	p, k := 0, 0
	for _, v := range x {
		if v == 0 {
			continue
		}
		s := 1
		if v < 0 {
			s = -1
		}
		if p != 0 && s != p {
			k++
		}
		p = s
	}
	return k
}
func TestEachCutAndDelayedWorkers(t *testing.T) {
	rng := rand.New(rand.NewSource(9143))
	xs := [][]int{nil, {0}, {1, -1, 0, 0, -1, 1, -2}}
	for l := 0; l < 21; l++ {
		a := make([]int, l)
		for i := range a {
			a[i] = rng.Intn(7) - 3
		}
		xs = append(xs, a)
	}
	for _, x := range xs {
		expected := reference(x)
		orig := slices.Clone(x)
		for n := 1; n <= 6; n++ {
			s, e := Scan(context.Background(), x, n, nil)
			if e != nil || s.Value() != expected {
				t.Fatalf("x=%v workers=%d result=%d want=%d err=%v", x, n, s.Value(), expected, e)
			}
		}
		if !slices.Equal(x, orig) {
			t.Fatal("input modified")
		}
	}
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	entered := make(chan int, 3)
	resume := make(chan struct{})
	defer close(resume)
	done := make(chan int, 1)
	x := []int{1, -1, 0, 0, -1, 1, -2}
	go func() {
		v, e := Scan(ctx, x, 3, func(k int) {
			entered <- k
			select {
			case <-resume:
			case <-ctx.Done():
			}
		})
		if e != nil {
			done <- -99999
			return
		}
		done <- v.Value()
	}()
	seen := map[int]bool{}
	for j := 0; j < 3; j++ {
		select {
		case k := <-entered:
			seen[k] = true
		case <-ctx.Done():
			t.Fatal("workers did not enter independently")
		}
	}
	if len(seen) != 3 {
		t.Fatal("repeated worker offsets", seen)
	}
	// Release workers through a bounded rendezvous, without timing assumptions.
	for i := 0; i < 3; i++ {
		select {
		case resume <- struct{}{}:
		case <-ctx.Done():
			t.Fatal("worker stuck")
		}
	}
	select {
	case got := <-done:
		if got != reference(x) {
			t.Fatalf("after resume: %d", got)
		}
	case <-ctx.Done():
		t.Fatal("collector stuck")
	}
}
