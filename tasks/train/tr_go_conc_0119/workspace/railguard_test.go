package trimframe

import (
	"testing"
)

func TestWrongFrameOperatorCannotReleaseRail(t *testing.T) {
	var rail Rail
	if !rail.Begin(0) {
		t.Fatal("zero is a real operator")
	}
	if rail.End(8) {
		t.Fatal("outsider released rail")
	}
	result := make(chan bool, 1)
	go func() { result <- rail.Begin(7) }()
	if <-result {
		t.Fatal("overlapping open frames")
	}
	if !rail.End(0) || !rail.Begin(9) {
		t.Fatal("owner could not transfer rail")
	}
}
