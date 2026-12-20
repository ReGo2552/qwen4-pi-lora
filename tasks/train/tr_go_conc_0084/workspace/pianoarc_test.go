package pianoarc

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

var inquiry = 9
var opening = []Mark{{9, 12}, {8, 8}, {10, 12}, {7, 4}, {11, 6}}
var finishing = Mark{10, 9}

const answer = 2

func TestPublication(t *testing.T) {
	m := New()
	m.Patch(opening...)
	if r, ok := m.Try(inquiry); ok {
		t.Fatalf("incomplete edition yielded %+v", r)
	}
	before := m.Sheet()
	rev := m.Patch(finishing)
	r, ok := m.Try(inquiry)
	if !ok || r.Value != answer || r.Revision != rev {
		t.Fatalf("after last mark: got %+v available=%v, want %d", r, ok, answer)
	}
	before.Marks[991] = 14
	if _, ok := m.Sheet().Marks[991]; ok {
		t.Fatal("editing old sheet changed current marks")
	}
}
func TestConditionalWriter(t *testing.T) {
	m := New()
	empty := m.Sheet()
	first, ok := m.ComparePatch(empty.Revision, opening...)
	if !ok || first != 1 {
		t.Fatalf("first patch=%d,%v", first, ok)
	}
	if got, ok := m.ComparePatch(empty.Revision, Mark{991, 91}); ok || got != first {
		t.Fatal("stale writer replaced new edition")
	}
	before := m.Sheet()
	if got := m.Patch([]Mark{}...); got != before.Revision {
		t.Fatal("empty patch created edition")
	}
	if !reflect.DeepEqual(before, m.Sheet()) {
		t.Fatal("empty patch changed marks")
	}
	duplicate := m.Patch(Mark{998, 1}, Mark{998, 9})
	if s := m.Sheet(); s.Marks[998] != 9 || s.Revision != duplicate {
		t.Fatal("last row of a patch did not win")
	}
}
func TestWakeAtEdition(t *testing.T) {
	m := New()
	m.Patch(opening...)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	type result struct {
		reading Reading
		err     error
	}
	out := make(chan result, 2)
	for i := 0; i < 2; i++ {
		go func() { r, err := m.Await(ctx, inquiry); out <- result{r, err} }()
	}
	for m.Listeners() != 2 {
		select {
		case bad := <-out:
			t.Fatalf("returned before edition: %+v", bad)
		case <-ctx.Done():
			t.Fatal("readers did not attach")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	rev := m.Patch(finishing)
	for i := 0; i < 2; i++ {
		v := <-out
		if v.err != nil || v.reading != (Reading{rev, answer}) {
			t.Fatalf("wake=%+v, want revision %d", v, rev)
		}
	}
	if m.Listeners() != 0 {
		t.Fatal("leaked listener count")
	}
}
func TestCancelledSnapshot(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := m.Sheet()
	if _, err := m.Await(ctx, inquiry); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled reader: %v", err)
	}
	if !reflect.DeepEqual(before, m.Sheet()) {
		t.Fatal("cancelled reader edited marks")
	}
}
func TestAtomicEdits(t *testing.T) {
	m := New()
	start := make(chan struct{})
	var wg sync.WaitGroup
	const count = 24
	for i := 1; i <= count; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			m.Patch(Mark{601, n}, Mark{602, -n})
			s := m.Sheet()
			if s.Marks[601] != -s.Marks[602] {
				t.Errorf("torn edition: %+v", s)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if s := m.Sheet(); s.Revision != count {
		t.Fatalf("revision=%d want %d", s.Revision, count)
	}
}
