package ringreferral

import (
	"context"
	"testing"
	"time"
)

func TestRefereeCannotRestoreOldReferral(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	entered, release := make(chan struct{}), make(chan struct{})
	won := make(chan bool, 1)
	go func() {
		ok, _ := m.Recheck(context.Background(), inquiry, func(Reading) Mark { close(entered); <-release; return Mark{691, 38} })
		won <- ok
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("admitted ring reviewer never started")
	}
	m.Patch(Mark{1, 817})
	close(release)
	if <-won {
		t.Fatal("stale reviewer accepted")
	}
	if _, ok := m.Sheet().Marks[691]; ok {
		t.Fatal("late patch persisted")
	}
}
