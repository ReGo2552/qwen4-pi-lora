package punchstrip

import (
	"context"
	"reflect"
	"testing"
)

func TestReusableStampStrip(t *testing.T) {
	s := NewRack()
	original := []int{1, 2}
	s.Post(original)
	original[0] = 5
	s.Post(original)
	a, e := s.Take(context.Background())
	if e != nil || !reflect.DeepEqual(a, []int{1, 2}) {
		t.Fatalf("stored strip overwritten: %v", a)
	}
	a[0] = -2
	b, _ := s.Take(context.Background())
	if b[0] != 5 {
		t.Fatal("successive stamp strips share mutable memory")
	}
}
