package weirvolume

import (
	"testing"
)

func TestRepeatedTankCannotBackTwoBuckets(t *testing.T) {
	var x Tray
	x.Fill(4, 3)
	if _, ok := x.Bucket([]int{4, 4}, 5); ok {
		t.Fatal("duplicate hose counted twice")
	}
	x.Fill(2, 2)
	out := make(chan bool, 2)
	for j := 0; j < 2; j++ {
		go func() { _, ok := x.Bucket([]int{4, 2}, 5); out <- ok }()
	}
	a, b := <-out, <-out
	if a == b {
		t.Fatal("exactly one bucket should be filled")
	}
}
