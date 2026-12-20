package pigmentundo

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestExactlyFullPigmentSample(t *testing.T) {
	s := NewStudio()
	s.Offer(8)
	s.Offer(-8)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	v, e := s.Sample(ctx, 2)
	if e != nil || !reflect.DeepEqual(v, []int{8, -8}) {
		t.Fatalf("full sample blocked: %v %v", v, e)
	}
	s.Offer(7)
	ctx2, stop := context.WithCancel(context.Background())
	stop()
	if _, e := s.Sample(ctx2, 2); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	last, e := s.Sample(context.Background(), 1)
	if e != nil || last[0] != 7 {
		t.Fatal("canceled take consumed prefix")
	}
}
