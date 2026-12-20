package heatcredits

import (
	"testing"
)

func TestExactFill(t *testing.T) {
	s := New(2)
	if !s.Start(2) || s.Start(1) || s.Stock() != 0 {
		t.Fatal(s.Stock())
	}
	s.Tick()
	s.Tick()
	s.Tick()
	if s.Stock() != 2 {
		t.Fatal(s.Stock())
	}
}
