package draftpage

import (
	"testing"
)

func TestUpdate(t *testing.T) {
	p := New("old", "copy")
	a := p.Read()
	b, ok := p.Commit(a.Version, "new", "body")
	if !ok || b.Version != 2 || b.Title != "new" || b.Body != "body" || p.Read() != b {
		t.Fatal(a, b)
	}
}
