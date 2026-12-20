package romanrule

import (
	"testing"
)

func TestTotalNotRecordedTwiceAtSameGeneration(t *testing.T) {
	var l Ledger
	start := make(chan struct{})
	out := make(chan bool, 8)
	for i := 0; i < 8; i++ {
		go func() { <-start; out <- l.Install(9, 0, 12, func(int) {}) }()
	}
	close(start)
	n := 0
	for i := 0; i < 8; i++ {
		if <-out {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("saved %d copies", n)
	}
	if !l.Install(4, 0, 7, func(int) {}) {
		t.Fatal("different ledger reused generation")
	}
}
