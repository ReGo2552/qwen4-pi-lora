package edition

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSameVersionIsNotNew(t *testing.T) {
	e := NewEdition("intro")
	ctx, c := context.WithCancel(context.Background())
	c()
	r, s, err := e.WaitAfter(ctx, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("returned unchanged %d/%q instead of waiting: %v", r, s, err)
	}
}
func TestFollowersSeeMatchingSnapshot(t *testing.T) {
	e := NewEdition("zero")
	ctx, c := context.WithTimeout(context.Background(), 2*time.Second)
	defer c()
	type pair struct {
		r   int
		s   string
		err error
	}
	out := make(chan pair, 10)
	for range 10 {
		go func() { r, s, err := e.WaitAfter(ctx, 2); out <- pair{r, s, err} }()
	}
	for _, s := range []string{"one", "two", "three"} {
		e.Replace(s)
	}
	for range 10 {
		p := <-out
		if p.r != 3 || p.s != "three" || p.err != nil {
			t.Fatal(p)
		}
	}
}
