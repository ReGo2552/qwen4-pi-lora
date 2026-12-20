package letterbouts

import (
	"context"
	"testing"
)

func TestTypesetterReadsAfterRelease(t *testing.T) {
	m := New()
	m.Patch(opening...)
	gate := make(chan struct{})
	done := make(chan bool, 1)
	go func() {
		r, ok, e := m.BeforeType(context.Background(), gate, inquiry)
		done <- ok && e == nil && r.Value == answer
	}()
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	close(gate)
	if !<-done {
		t.Fatal("release lost the committed transition")
	}
}
