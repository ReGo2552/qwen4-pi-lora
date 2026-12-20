package pressharmonic

import (
	"testing"
)

func TestSecondProbeCannotOvertakePendingPulse(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	var p Probes
	start, done := make(chan struct{}), make(chan struct{})
	release := make(chan struct{})
	go func() { p.Pulse(m, inquiry, func(Reading) { close(start); <-release }); close(done) }()
	<-start
	called := false
	p.Pulse(m, inquiry, func(Reading) { called = true })
	close(release)
	<-done
	if called {
		t.Fatal("duplicate pulse while first still printing")
	}
}
