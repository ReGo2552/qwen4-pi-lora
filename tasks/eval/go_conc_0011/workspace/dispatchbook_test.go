package dispatchbook

import (
	"slices"
	"testing"
)

func TestIndex(t *testing.T) {
	b := New()
	b.Put("west", []string{"square"})
	b.Put("east", []string{"park"})
	if !slices.Equal(b.List(), []string{"east", "west"}) {
		t.Fatal(b.List())
	}
	if !b.Remove("east") || b.Remove("east") {
		t.Fatal("delete")
	}
	if _, ok := b.View("east"); ok {
		t.Fatal("removed route")
	}
}
