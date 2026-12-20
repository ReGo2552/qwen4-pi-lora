package deskleases

import (
	"testing"
)

func TestHandoff(t *testing.T) {
	o := New()
	t1 := o.Claim("G", "alice")
	t2 := o.Claim("G", "bob")
	if o.Release(t1) || !o.Release(t2) || o.Release(t2) {
		t.Fatal("release order")
	}
	if _, ok := o.Owner("G"); ok {
		t.Fatal("room still leased")
	}
}
