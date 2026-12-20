package deskleases

import (
	"testing"
)

type booking struct{ room, editor string }

func TestDayAtTheOffice(t *testing.T) {
	o := New()
	roster := []booking{{"cyan", "Pat"}, {"orange", "Sam"}, {"pink", "Lee"}}
	claims := make(map[string]Token)
	for _, b := range roster {
		tok := o.Claim(b.room, b.editor)
		if tok.Room != b.room || tok.Owner != b.editor || tok.Revision == 0 {
			t.Errorf("malformed claim: %+v", tok)
		}
		claims[b.room] = tok
	}
	changed := o.Claim("orange", "Jo")
	if old := claims["orange"]; o.Release(old) {
		t.Fatal("old editor checked out replacement")
	}
	if owner, ok := o.Owner("orange"); !ok || owner != "Jo" {
		t.Fatal(owner, ok)
	}
	for _, room := range []string{"cyan", "pink"} {
		if !o.Release(claims[room]) {
			t.Fatal("could not check out", room)
		}
		if _, ok := o.Owner(room); ok {
			t.Errorf("%s still occupied", room)
		}
	}
	if !o.Release(changed) {
		t.Fatal("closing office")
	}
}
func TestIndependentOffices(t *testing.T) {
	a, b := New(), New()
	a.Claim("1", "Ada")
	b.Claim("1", "Bea")
	if x, ok := a.Owner("1"); !ok || x != "Ada" {
		t.Fatal(x, ok)
	}
	if x, ok := b.Owner("1"); !ok || x != "Bea" {
		t.Fatal(x, ok)
	}
}
