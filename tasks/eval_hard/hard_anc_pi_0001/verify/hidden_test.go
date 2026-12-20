package archive_test

import (
	"bytes"
	"encoding/json"
	a "example.local/hard_anc_pi_0001"
	"reflect"
	"testing"
)

func put(t *testing.T, c *a.Catalog, r a.Ref) {
	t.Helper()
	if err := c.Insert(a.Entry{Ref: r, Title: "Edition " + r.Shelf, Year: 2000, Tags: []string{"z", "a", "a"}}); err != nil {
		t.Fatalf("insert %v: %v", r, err)
	}
}
func relation(t *testing.T, c *a.Catalog, x, y a.Ref, kind string) {
	t.Helper()
	if err := c.Relate(a.Link{From: x, To: y, Kind: kind}); err != nil {
		t.Fatal(err)
	}
}
func TestIdentityNotBareOrJoined(t *testing.T) {
	c := a.New()
	ids := []a.Ref{{"a", "b/c"}, {"a/b", "c"}, {"other", "c"}, {"2:a", "x:y"}, {"a:", "x:y"}}
	for _, r := range ids {
		put(t, c, r)
	}
	if c.Count() != len(ids) {
		t.Fatal(c.Count())
	}
	for i, r := range ids {
		relation(t, c, r, ids[(i+1)%len(ids)], "see")
		got, ok := c.Get(r)
		if !ok || got.Title != "Edition "+r.Shelf || !reflect.DeepEqual(got.Tags, []string{"a", "z"}) {
			t.Fatal(got, ok)
		}
		got.Tags[0] = "changed"
	}
	rs, err := c.Reach(ids[0], "see", 8)
	if err != nil || !reflect.DeepEqual(rs, ids[1:]) {
		t.Fatal(rs, err)
	}
}
func TestBothEndsAndExactSelfLinks(t *testing.T) {
	c := a.New()
	x := a.Ref{"marble", "1"}
	y := a.Ref{"paper", "2"}
	z := a.Ref{"linen", "3"}
	for _, r := range []a.Ref{x, y} {
		put(t, c, r)
	}
	for _, l := range []a.Link{{x, y, "copy"}, {x, x, "self"}, {y, x, "copy"}, {y, x, "other"}} {
		relation(t, c, l.From, l.To, l.Kind)
	}
	if err := c.Refile(x, z); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Get(x); ok {
		t.Fatal("old entry remains")
	}
	links := c.Links()
	want := []a.Link{{z, z, "self"}, {z, y, "copy"}, {y, z, "copy"}, {y, z, "other"}}
	if !reflect.DeepEqual(links, want) {
		t.Fatalf("rewritten links=%v want %v", links, want)
	}
	if err := c.Remove(z); err != nil || len(c.Links()) != 0 {
		t.Fatal(c.Links(), err)
	}
}
func TestSnapshotAtomicCompatibility(t *testing.T) {
	c := a.New()
	old := []byte(`{"version":1,"entries":[{"number":"x","title":"A","year":42}],"links":[{"from":"x","to":"x","kind":"same"}]}`)
	if err := c.Import(old); err != nil {
		t.Fatal(err)
	}
	r := a.Ref{"main", "x"}
	if _, ok := c.Get(r); !ok {
		t.Fatal("legacy default shelf")
	}
	if err := c.Refile(r, a.Ref{"annex", "2"}); err != nil {
		t.Fatal(err)
	}
	snap, _ := c.Export()
	var v struct{ Version int }
	if json.Unmarshal(snap, &v) != nil || v.Version != 2 {
		t.Fatal(string(snap))
	}
	cc := a.New()
	if err := cc.Import(snap); err != nil || !c.Same(cc) {
		t.Fatalf("v2 roundtrip %s: %v", snap, err)
	}
	if err := cc.Import([]byte(`{"version":2,"entries":[],"links":[{"from":{"shelf":"main","number":"x"},"to":{"shelf":"main","number":"y"},"kind":"s"}]}`)); err == nil {
		t.Fatal("accepted dangling reference")
	}
	again, _ := cc.Export()
	if !bytes.Equal(snap, again) {
		t.Fatal("failed import changed catalog")
	}
}
func TestAtomicBatchAndIndexIsolation(t *testing.T) {
	c := a.New()
	x := a.Ref{"a", "1"}
	y := a.Ref{"b", "2"}
	z := a.Ref{"c", "3"}
	put(t, c, x)
	put(t, c, y)
	relation(t, c, y, x, "copy")
	before, _ := c.Export()
	if err := c.Batch([]a.Change{{Op: "refile", From: x, To: z}, {Op: "refile", From: z, To: y}}); err == nil {
		t.Fatal("collision not rejected")
	}
	got, _ := c.Export()
	if !bytes.Equal(before, got) {
		t.Fatal("failed batch changed state")
	}
	if err := c.Refile(x, x); err != nil {
		t.Fatal(err)
	}
	if err := c.Refile(a.Ref{"absent", "1"}, z); err == nil {
		t.Fatal("unknown source accepted")
	}
}
