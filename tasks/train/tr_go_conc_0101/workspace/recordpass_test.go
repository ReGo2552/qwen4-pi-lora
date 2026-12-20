package punchloop

import (
	"testing"
	"time"
)

func TestNewTakeWhilePrinterIsWorking(t *testing.T) {
	var p Punch
	old := p.Arm(1)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan bool, 1)
	go func() { done <- p.Copy(1, old, func() { close(entered); <-release }) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("take not admitted")
	}
	latest := p.Arm(1)
	close(release)
	if !<-done {
		t.Fatal("first copy lost")
	}
	if !p.Copy(1, latest, func() {}) {
		t.Fatal("previous printer erased a newer take")
	}
}
