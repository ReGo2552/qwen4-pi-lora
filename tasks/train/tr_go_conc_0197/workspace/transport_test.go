package overdubspan

import "testing"

func TestDependentOverdubsAppearAsChain(t *testing.T) {
	box := NewInbox()
	mk := func(k int) Event { return Event{Writer: 2, No: k, Beat: k} }
	zero := ID{}
	for _, p := range [][2]int{{4, 3}, {3, 2}, {2, 1}, {7, 6}} {
		if err := box.Stamp(mk(p[0]), mk(p[1]).Key()); err != nil {
			t.Fatal(err)
		}
	}
	if len(box.Reader().Events()) != 0 {
		t.Fatal("blocked notes leaked to readers")
	}
	if e := box.Stamp(mk(1), zero); e != nil {
		t.Fatal(e)
	}
	got := box.Reader().Events()
	if len(got) != 4 || got[3].No != 4 {
		t.Fatalf("contiguous unlocked chain lost: %v", got)
	}
}
