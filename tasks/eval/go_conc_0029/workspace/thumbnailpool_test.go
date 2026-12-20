package thumbnailpool

import (
	"testing"
)

func TestTrimmed(t *testing.T) {
	s := New(2)
	s.Store("page", []byte("aqua"))
	v, ok := s.Pull("page")
	if !ok || string(v) != "aq" {
		t.Fatal(v, ok)
	}
	if !s.Drop("page") || s.Drop("page") {
		t.Fatal("drop")
	}
}
