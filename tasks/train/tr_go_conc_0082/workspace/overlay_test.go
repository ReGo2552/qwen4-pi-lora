package inkcontour

import (
	"testing"
)

func TestWetInkOwnership(t *testing.T) {
	var o Overlay
	init := Mark{9, 31}
	o.Pen(init)
	m := New()
	arrived, release := make(chan struct{}), make(chan struct{})
	done := make(chan struct{})
	go func() { o.Send(func(rows []Mark) { close(arrived); <-release; m.Patch(rows...) }); close(done) }()
	<-arrived
	o.Pen(Mark{9, 92})
	close(release)
	<-done
	if m.Sheet().Marks[9] != 31 {
		t.Fatal("next stroke rewrote submitted overlay")
	}
	o.Send(func(rows []Mark) { m.Patch(rows...) })
	if m.Sheet().Marks[9] != 92 {
		t.Fatal("next stroke lost")
	}
}
