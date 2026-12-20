package loomdivisor

import (
	"testing"
)

func TestOneCombPerEdition(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	var trial Trial
	start := make(chan struct{})
	out := make(chan bool, 12)
	for i := 0; i < 12; i++ {
		go func() { <-start; _, ok := trial.Withdraw(m, inquiry); out <- ok }()
	}
	close(start)
	n := 0
	for i := 0; i < 12; i++ {
		if <-out {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d heads withdrew a single edition", n)
	}
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	if _, ok := trial.Withdraw(m, inquiry); !ok {
		t.Fatal("new calibration already spent")
	}
}
