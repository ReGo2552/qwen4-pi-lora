package waxguard

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestFailedCutRestoresOnlyUnreplacedExposure(t *testing.T) {
	b := &ExposureInbox{}
	b.Put("negative", patterned(2, 2))
	b.Put("label", patterned(3, 2))
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	fail := errors.New("bad print")
	go func() {
		defer close(done)
		_, _ = b.CutExposure(context.Background(), func(context.Context, int, int, int) error { once.Do(func() { close(entered) }); <-release; return fail })
	}()
	<-entered
	b.Put("negative", patterned(5, 2))
	close(release)
	<-done
	keep, e := b.CutExposure(context.Background(), nil)
	if e != nil || len(keep) != 2 || keep["negative"].Height != 5 || keep["label"].Height != 3 {
		t.Fatalf("replayed rollback over a newer paint: %+v %v", keep, e)
	}
	next, e := b.CutExposure(context.Background(), nil)
	if e != nil || len(next) != 0 {
		t.Fatalf("cut not drained: %v", next)
	}
}
