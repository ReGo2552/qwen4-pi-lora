package walkshelf

import (
	"slices"
	"testing"
)

func TestEarlyStop(t *testing.T) {
	s := New()
	s.Put("b", "Botany")
	s.Put("a", "Atlas")
	var got []Entry
	s.Walk(func(e Entry) bool { got = append(got, e); return false })
	if !slices.Equal(got, []Entry{{"a", "Atlas"}}) {
		t.Fatal(got)
	}
}
