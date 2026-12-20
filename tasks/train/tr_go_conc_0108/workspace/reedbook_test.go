package reedclocks

import (
	"reflect"
	"testing"
)

func TestOrganForkOwnsDepressedKeys(t *testing.T) {
	b := NewBook()
	b.Play(1, "open", 3)
	b.Play(1, "beat", 4)
	if !b.Fork(1, 2) || b.Fork(1, 2) {
		t.Fatal("fork admission")
	}
	got := b.Play(2, "close", 3)
	b.Play(1, "beat", 5)
	orig := b.Play(1, "close", 3)
	if !reflect.DeepEqual(got, []int{4}) || !reflect.DeepEqual(orig, []int{9}) {
		t.Fatalf("coupled fork: %v %v", got, orig)
	}
}
