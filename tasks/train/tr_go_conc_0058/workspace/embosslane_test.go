package embosslane

import (
	"testing"
)

func TestIndependentDrives(t *testing.T) {
	p := New(2)
	in := make(chan int, 2)
	release := make(chan struct{})
	defer close(release)
	for i := 0; i < 2; i++ {
		go func(k int) { p.Use(k, func() { in <- k; <-release }) }(i)
	}
	a, b := receiveWithin(t, in), receiveWithin(t, in)
	if a == b {
		t.Fatal(a, b)
	}
}

func TestDriveRecoveredAfterPanic(t *testing.T) {
	p := New(1)
	func() {
		defer func() {
			if recover() != "die" {
				t.Fatal("missing die error")
			}
		}()
		p.Use(0, func() { panic("die") })
	}()
	finished := make(chan struct{})
	go func() { p.Use(0, func() { close(finished) }) }()
	endedWithin(t, finished)
	if p.Use(-1, func() { t.Fatal("ran invalid press") }) {
		t.Fatal("negative lane")
	}
}
