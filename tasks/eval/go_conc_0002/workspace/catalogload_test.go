package catalogload

import (
	"context"
	"testing"
)

func TestCatalogCaches(t *testing.T) {
	calls := 0
	c := NewCatalog(func(k string) (string, error) { calls++; return "thumbnail:" + k, nil })
	for range 3 {
		s, e := c.Lookup(context.Background(), "a")
		if s != "thumbnail:a" || e != nil {
			t.Fatal(s, e)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
