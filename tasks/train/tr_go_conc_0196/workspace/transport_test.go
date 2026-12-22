package rubslide

import "testing"

func TestPeerHasAnInteriorHole(t *testing.T) {
	r := New()
	for _, s := range []int{9, 3, 7, 5} {
		if e := r.Absorb([]Event{{Writer: 2, No: s, Beat: 20 - s}}); e != nil {
			t.Fatal(e)
		}
	}
	_ = r.Absorb([]Event{{Writer: 4, No: 4}})
	ranges := []Span{{2, 1, 3}, {2, 7, 10}}
	got := r.Delta(ranges, 1)
	if len(got) != 1 || got[0].No != 5 || got[0].Writer != 2 {
		t.Fatalf("range summary suppressed interior gap: %+v", got)
	}
	got[0].No = 77
	if got = r.Delta(ranges, 8); len(got) != 2 || got[1].Writer != 4 {
		t.Fatalf("limit or ownership %+v", got)
	}
}
