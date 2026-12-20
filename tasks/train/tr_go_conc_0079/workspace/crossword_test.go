package crossslips

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

var across = Word{2, 1, 'H', "MINT"}
var down = Word{1, 2, 'V', "TIN"}

func put(t *testing.T, b *Board, w Word) Ticket {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	h, e := b.Place(ctx, w)
	if e != nil {
		t.Fatalf("placing %+v: %v", w, e)
	}
	return h
}
func TestPerpendicularLettersMustMatch(t *testing.T) {
	b := New(6, 7)
	put(t, b, across)
	for _, x := range []struct {
		word Word
		fits bool
	}{
		{down, true}, {Word{1, 2, 'V', "TO"}, false}, {Word{2, 1, 'H', "MINT"}, false},
		{Word{0, 6, 'V', "QZ"}, true}, {Word{1, 4, 'V', "AT"}, true},
	} {
		got, e := b.Can(x.word)
		if e != nil || got != x.fits {
			t.Errorf("%+v availability %v,%v want %v", x.word, got, e, x.fits)
		}
	}
}
func TestLiftPreservesCrossing(t *testing.T) {
	b := New(6, 7)
	h := put(t, b, across)
	v := put(t, b, down)
	before := b.Snapshot()
	if before.Words != 2 || len(before.Letters) != 6 || before.Letters[Cell{2, 2}] != 'I' {
		t.Fatalf("both slips %+v", before)
	}
	if !b.Lift(h) || b.Lift(h) {
		t.Fatal("across ticket did not invalidate")
	}
	after := b.Snapshot()
	want := map[Cell]byte{{1, 2}: 'T', {2, 2}: 'I', {3, 2}: 'N'}
	if after.Words != 1 || !reflect.DeepEqual(after.Letters, want) {
		t.Fatalf("lifting across erased vertical type: %+v", after)
	}
	if !b.Lift(v) || len(b.Snapshot().Letters) != 0 {
		t.Fatal("type remained after last ticket")
	}
}
func TestBadSlipsLeavePaperClean(t *testing.T) {
	b := New(3, 4)
	cases := []Word{{0, 0, 'h', "GO"}, {0, 0, 'V', "A"}, {2, 2, 'V', "OF"}, {0, 3, 'H', "AB"},
		{-1, 1, 'H', "GO"}, {1, 0, 'H', "bA"}, {0, 0, 'V', "QQ2"}}
	for _, w := range cases {
		if x, e := b.Can(w); x || !errors.Is(e, ErrWord) {
			t.Fatalf("invalid availability %+v: %v/%v", w, x, e)
		}
		if _, e := b.Place(context.Background(), w); !errors.Is(e, ErrWord) {
			t.Fatalf("invalid write %+v: %v", w, e)
		}
	}
	if s := b.Snapshot(); s.Words != 0 || len(s.Letters) != 0 {
		t.Fatal("invalid jobs marked paper")
	}
}
func TestPreCancelledDoesNotPlace(t *testing.T) {
	b := New(6, 7)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := b.Place(ctx, across); !errors.Is(e, context.Canceled) {
		t.Fatalf("canceled writer returned %v", e)
	}
	if b.Snapshot().Words != 0 || b.Waiting() != 0 {
		t.Fatal("pre-cancel reserved letters")
	}
}
func TestOneOwnerAtATime(t *testing.T) {
	b := New(6, 7)
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	var wg sync.WaitGroup
	begin := make(chan struct{})
	for n := 0; n < 12; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-begin
			h, e := b.Place(ctx, across)
			if e != nil {
				t.Errorf("writer missed turn: %v", e)
				return
			}
			s := b.Snapshot()
			if s.Words != 1 || len(s.Letters) != 4 {
				t.Errorf("overlapping or torn across slips: %+v", s)
			}
			if !b.Lift(h) {
				t.Errorf("writer lost its ticket")
			}
		}()
	}
	close(begin)
	wg.Wait()
	if s := b.Snapshot(); s.Words != 0 || b.Waiting() != 0 {
		t.Fatalf("dangling reservations: %+v", s)
	}
}
func TestFreshSnapshotIsOwned(t *testing.T) {
	b := New(6, 7)
	h := put(t, b, across)
	s := b.Snapshot()
	s.Letters[Cell{2, 1}] = 'Z'
	if got := b.Snapshot().Letters[Cell{2, 1}]; got != 'M' {
		t.Fatalf("shared glyph map: %c", got)
	}
	b.Lift(h)
	if len(s.Letters) != 4 {
		t.Fatal("old snapshot was cleared on lift")
	}
}
