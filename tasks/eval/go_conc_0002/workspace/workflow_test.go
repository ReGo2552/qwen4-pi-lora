package catalogload

import (
	"context"
	"fmt"
	"slices"
	"testing"
)

type fileCatalog struct {
	calls   map[string]int
	posters map[string]string
}

func (f *fileCatalog) load(k string) (string, error) {
	f.calls[k]++
	v, ok := f.posters[k]
	if !ok {
		return "", fmt.Errorf("card %q is still being printed", k)
	}
	return v, nil
}

// The catalog view displays repeated titles. A missing print can become available later.
func TestCatalogueWalk(t *testing.T) {
	files := fileCatalog{calls: map[string]int{}, posters: map[string]string{"owl": "Evening", "tree": "Oak"}}
	c := NewCatalog(files.load)
	itinerary := []string{"owl", "tree", "owl", "tree", "owl"}
	var titles []string
	for _, key := range itinerary {
		v, e := c.Lookup(context.Background(), key)
		if e != nil {
			t.Fatal(key, e)
		}
		titles = append(titles, v)
	}
	if !slices.Equal(titles, []string{"Evening", "Oak", "Evening", "Oak", "Evening"}) {
		t.Fatal(titles)
	}
	if files.calls["owl"] != 1 || files.calls["tree"] != 1 {
		t.Fatal("unnecessary loads", files.calls)
	}
	if _, e := c.Lookup(context.Background(), "river"); e == nil {
		t.Fatal("expected unavailable")
	}
	files.posters["river"] = "Floodplain"
	if v, e := c.Lookup(context.Background(), "river"); e != nil || v != "Floodplain" {
		t.Fatal(v, e)
	}
}
