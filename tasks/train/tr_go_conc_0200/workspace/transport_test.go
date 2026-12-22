package gelpasses

import (
	"sync"
	"testing"
)

func TestReviewReopensOnlyOnUnseenAlternative(t *testing.T) {
	c := &Contests{}
	a := Event{Writer: 1, No: 2, Value: 3}
	b := a
	b.Value = 4
	d := a
	d.Lane = 3
	other := Event{Writer: 4, No: 2, Lane: 1}
	if c.Choose(a) {
		t.Fatal("accepted version never staged")
	}
	c.Stage(a)
	c.Stage(other)
	old := c.Freeze()
	if c.Choose(b) {
		t.Fatal("selected unknown sibling")
	}
	c.Stage(b)
	if _, ok := c.Freeze().Lookup(a.Key()); ok {
		t.Fatal("conflict visible before review")
	}
	if !c.Choose(b) {
		t.Fatal("could not select staged version")
	}
	c.Stage(a)
	c.Stage(b)
	chosen := c.Freeze()
	if got, ok := chosen.Lookup(b.Key()); !ok || got != b {
		t.Fatal("duplicate revoked a valid selection")
	}
	if err := c.Stage(d); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Freeze().Lookup(b.Key()); ok {
		t.Fatal("unreviewed late alternative was hidden by a stale selection")
	}
	if got, ok := old.Lookup(a.Key()); !ok || got != a {
		t.Fatal("edits retroactively changed earlier snapshot")
	}
	if got, ok := chosen.Lookup(b.Key()); !ok || got != b {
		t.Fatal("later conflict invalidated a previously frozen result")
	}
	if v, ok := c.Freeze().Lookup(other.Key()); !ok || v != other {
		t.Fatal("unrelated writer quarantined")
	}
}
func TestParallelReviewIntake(t *testing.T) {
	c := &Contests{}
	var g sync.WaitGroup
	for i := 0; i < 8; i++ {
		g.Add(1)
		go func(k int) {
			defer g.Done()
			e := Event{Writer: k, No: 4, Value: k}
			_ = c.Stage(e)
			_ = c.Freeze()
			c.Choose(e)
		}(i)
	}
	g.Wait()
	if len(c.Freeze().Events()) != 8 {
		t.Fatal("independent reviewed keys disappeared")
	}
}
