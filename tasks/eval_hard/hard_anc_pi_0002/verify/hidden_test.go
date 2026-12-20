package captions_test

import (
	"bytes"
	c "example.local/hard_anc_pi_0002"
	"reflect"
	"strings"
	"testing"
)

func TestMapContract(t *testing.T) {
	s := []c.Span{{8, 10}, {2, 4}, {7, 8}, {4, 5}, {1, 1}}
	old := append([]c.Span{}, s...)
	m, err := c.NewMap(12, s)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(old, s) || !reflect.DeepEqual(m.Cuts(), []c.Span{{2, 5}, {7, 10}}) || m.Duration() != 6 {
		t.Fatalf("normalize %v %v %d", s, m.Cuts(), m.Duration())
	}
	src := []int{0, 1, 5, 6, 10, 11}
	for i, n := range src {
		v, ok := m.AtOutput(i)
		u, ok2 := m.AtSource(n)
		if !ok || !ok2 || v != n || u != i {
			t.Fatalf("%d: %d %d", i, v, u)
		}
	}
	for _, n := range []int{-1, 2, 4, 7, 9, 12} {
		if _, ok := m.AtSource(n); ok {
			t.Fatal("removed frame maps", n)
		}
	}
	for _, q := range []struct {
		n  int
		s  string
		v  int
		ok bool
	}{{2, "left", 2, true}, {2, "right", 5, true}, {4, "left", 7, true}, {4, "right", 10, true}, {0, "left", 0, false}, {6, "right", 0, false}, {0, "right", 0, true}, {6, "left", 12, true}, {0, "x", 0, false}} {
		v, ok := m.Boundary(q.n, q.s)
		if ok != q.ok || ok && v != q.v {
			t.Fatalf("boundary %+v: %v,%v", q, v, ok)
		}
	}
}
func TestProjectionCrossingCuts(t *testing.T) {
	m, _ := c.NewMap(14, []c.Span{{0, 2}, {5, 8}, {10, 11}})
	tr := c.Track{Length: 14, Cues: []c.Cue{{"B", c.Span{3, 5}, "two", "a"}, {"A", c.Span{3, 12}, "one", "b"}, {"gone", c.Span{5, 7}, "x", "a"}}, Chapters: []c.Chapter{{"lost", 6}, {"seam", 8}, {"first", 2}, {"again", 8}}}
	r, err := c.Project(tr, m)
	if err != nil {
		t.Fatal(err)
	}
	want := []c.Fragment{{"B", 1, c.Span{1, 3}, c.Span{3, 5}, "two", "a"}, {"A", 1, c.Span{1, 3}, c.Span{3, 5}, "one", "b"}, {"A", 2, c.Span{3, 5}, c.Span{8, 10}, "one", "b"}, {"A", 3, c.Span{5, 6}, c.Span{11, 12}, "one", "b"}}
	if !reflect.DeepEqual(r.Captions, want) {
		t.Fatalf("fragments=%+v", r.Captions)
	}
	if !reflect.DeepEqual(r.Chapters, []c.Chapter{{"first", 0}, {"seam", 3}, {"again", 3}}) {
		t.Fatal(r.Chapters)
	}
	if len(r.Active(3)) != 1 || r.Active(3)[0].Part != 2 {
		t.Fatal(r.Active(3))
	}
	ps, _ := m.Parts(c.Span{3, 12})
	for _, p := range ps {
		rev, err := m.InverseParts(p.Output)
		if err != nil || len(rev) != 1 || rev[0] != p {
			t.Fatal(p, rev, err)
		}
	}
	var v bytes.Buffer
	if err := c.WriteVTT(&v, r, c.Rate{25, 1}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(v.String(), "A.2\n00:00:00.120 --> 00:00:00.200\none") {
		t.Fatal(v.String())
	}
}
func TestEachFrameAgainstIndependentProjection(t *testing.T) {
	for mask := 0; mask < 64; mask++ {
		var cuts []c.Span
		var keep []int
		for i := 0; i < 6; i++ {
			if mask&(1<<i) != 0 {
				cuts = append(cuts, c.Span{i, i + 1})
			} else {
				keep = append(keep, i)
			}
		}
		m, err := c.NewMap(6, cuts)
		if err != nil {
			t.Fatal(err)
		}
		for a := 0; a <= 6; a++ {
			for b := a; b <= 6; b++ {
				ps, err := m.Parts(c.Span{a, b})
				if err != nil {
					t.Fatal(err)
				}
				var got, want []int
				for _, p := range ps {
					if p.Source.Len() != p.Output.Len() || p.Source.Empty() {
						t.Fatal(p)
					}
					for i := p.Output.Start; i < p.Output.End; i++ {
						if i < 0 || i >= len(keep) || p.Source.Start+i-p.Output.Start != keep[i] {
							t.Fatalf("mask=%d pieces=%v", mask, ps)
						}
						got = append(got, i)
					}
				}
				for i, v := range keep {
					if a <= v && v < b {
						want = append(want, i)
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatal(mask, a, b, got, want)
				}
			}
		}
	}
}
func TestVTTExclusiveEndAndValidation(t *testing.T) {
	m, _ := c.NewMap(2, nil)
	r, err := c.Project(c.Track{Length: 2, Cues: []c.Cue{{"q", c.Span{1, 2}, "Hi", ""}}}, m)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	c.WriteVTT(&b, r, c.Rate{30000, 1001})
	if !strings.Contains(b.String(), "00:00:00.033 --> 00:00:00.066") {
		t.Fatal(b.String())
	}
	if _, err := c.NewMap(4, []c.Span{{1, 5}}); err == nil {
		t.Fatal("invalid cut accepted")
	}
	if _, err := m.Parts(c.Span{2, 1}); err == nil {
		t.Fatal("reversed span")
	}
}
