package syringelevel

import (
	"testing"
)

func TestSimultaneousPoursConserveSample(t *testing.T) {
	var pair Pipettes
	pair.Configure(10, 4, 9)
	out := make(chan int, 3)
	for i := 0; i < 3; i++ {
		go func() { out <- pair.Pour(3) }()
	}
	total := 0
	for i := 0; i < 3; i++ {
		total += <-out
	}
	l, r := pair.Levels()
	if total != 4 || l != 5 || r != 4 {
		t.Fatalf("sample lost during concurrent pours %d %d %d", total, l, r)
	}
}
