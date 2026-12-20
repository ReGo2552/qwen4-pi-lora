package retryindex

import (
	"sync/atomic"
	"testing"
)

func TestEmptyIsValid(t *testing.T) {
	var count atomic.Int32
	i := New(func() (string, error) { count.Add(1); return "", nil })
	for range 4 {
		v, e := i.Get()
		if v != "" || e != nil {
			t.Fatal(v, e)
		}
	}
	if count.Load() != 1 {
		t.Fatal(count.Load())
	}
}
