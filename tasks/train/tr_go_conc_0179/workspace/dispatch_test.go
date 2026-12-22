package cardaperture

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestInvalidWorkbooksAreRejectedBeforeDispatch(t *testing.T) {
	for _, b := range []Book{
		{[]uint16{3}, []Link{{Left: -1}}}, {nil, []Link{{}}}, {[]uint16{1}, []Link{{Right: 1}}},
		{[]uint16{3}, []Link{{N: -1}}}, {[]uint16{3}, []Link{{K: 16}}},
		{make([]uint16, 257), nil},
	} {
		calls := 0
		got, e := Resolve(context.Background(), b, 2, func(context.Context, int) error { calls++; return nil })
		if got != nil || !errors.Is(e, ErrBook) || calls != 0 {
			t.Errorf("%+v => %v, %v, %d calls", b, got, e, calls)
		}
	}
}
func TestDetachedEmptyAndSingleton(t *testing.T) {
	for _, opts := range [][]uint16{{}, {0}, {65535}, {0, 8, 2, 65535}} {
		held := slices.Clone(opts)
		got, e := Resolve(context.Background(), Book{Options: opts}, 3, nil)
		if e != nil || !slices.Equal(got, held) {
			t.Fatalf("unconstrained rows %v: %v %v", opts, got, e)
		}
		if len(got) > 0 {
			got[len(got)-1] ^= 1
		}
		if !slices.Equal(opts, held) {
			t.Fatal("owned caller domain mutated after return")
		}
	}
}
func TestHookAbortsWithoutPartialReport(t *testing.T) {
	fail := errors.New("proof board removed")
	b := Book{Options: []uint16{65535, 65535}, Links: []Link{{0, 1, 1, 2}}}
	got, e := Resolve(context.Background(), b, 1, func(_ context.Context, id int) error {
		if id != 0 {
			t.Errorf("observer sees unknown edge %d", id)
		}
		return fail
	})
	if e != fail || got != nil {
		t.Fatalf("got partial %v or lost cause %v", got, e)
	}
}
func TestIndependentComponentsMeet(t *testing.T) {
	b := Book{Options: []uint16{65535, 65535, 65535, 65535}, Links: []Link{{0, 1, 2, 2}, {2, 3, 7, 3}}}
	c, stop := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer stop()
	var arrived atomic.Int32
	gate := make(chan struct{})
	fail := errors.New("examiner released panel")
	_, e := Resolve(c, b, 4, func(ctx context.Context, id int) error {
		// At least two independent work items should make progress together.
		n := arrived.Add(1)
		if n == 2 {
			close(gate)
		}
		select {
		case <-gate:
			return fail
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	if e != fail || arrived.Load() < 2 {
		t.Fatalf("workers did not rendezvous: %d %v", arrived.Load(), e)
	}
}
func TestStableReportAndUnalteredLinks(t *testing.T) {
	b := Book{Options: []uint16{127, 119, 63, 255}, Links: []Link{{0, 1, 1, 4}, {1, 2, 2, 3}, {2, 3, 1, 7}}}
	opts, links := slices.Clone(b.Options), slices.Clone(b.Links)
	first, e := Resolve(context.Background(), b, 2, nil)
	if e != nil {
		t.Fatal(e)
	}
	second, e := Resolve(context.Background(), Book{first, b.Links}, 3, nil)
	if e != nil || !slices.Equal(first, second) {
		t.Fatalf("not a fixed point: %v then %v", first, second)
	}
	if !slices.Equal(opts, b.Options) || !reflect.DeepEqual(links, b.Links) {
		t.Fatal("modified original workbook")
	}
}
