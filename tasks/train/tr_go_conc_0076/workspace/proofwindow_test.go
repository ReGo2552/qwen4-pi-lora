package quiltseam

import (
	"context"
	"errors"
	"testing"
)

func TestProofNotVisibleBeforeEOF(t *testing.T) {
	m := New()
	ch := make(chan Mark)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, _, e := m.InstallProof(ctx, 0, ch); done <- e }()
	ch <- Mark{100, 7}
	ch <- Mark{200, 4}
	if s := m.Sheet(); s.Revision != 0 {
		t.Errorf("unbound proof leaked: %+v", s)
	}
	cancel()
	if e := <-done; !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if s := m.Sheet(); len(s.Marks) != 0 {
		t.Fatal("cancel installed marks")
	}
	ch2 := make(chan Mark, 1)
	ch2 <- Mark{3, 8}
	close(ch2)
	m.Patch(Mark{1, 1})
	_, won, e := m.InstallProof(context.Background(), 0, ch2)
	if won || e != nil {
		t.Fatalf("stale proof accepted: %v %v", won, e)
	}
}
