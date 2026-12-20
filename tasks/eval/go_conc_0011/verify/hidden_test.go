package dispatchbook

import (
	"slices"
	"sync"
	"testing"
)

func TestViewDoesNotWriteThrough(t *testing.T) {
	b := New()
	src := []string{"docks", "museum"}
	b.Put("7", src)
	src[0] = "changed"
	a, ok := b.View("7")
	c, _ := b.View("7")
	if !ok || len(a) != 2 || len(c) != 2 {
		t.Fatal("missing route")
	}
	a[1] = "riverside"
	if c[0] != "docks" || c[1] != "museum" {
		t.Fatalf("borrowed mutable slice: %q", c)
	}
	d, _ := b.View("7")
	if !slices.Equal(d, []string{"docks", "museum"}) {
		t.Fatal(d)
	}
}
func TestEditsInSeparateWindows(t *testing.T) {
	b := New()
	b.Put("x", []string{"original"})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				v, _ := b.View("x")
				v[0] = "draft"
			}
		}()
	}
	wg.Wait()
	v, _ := b.View("x")
	if v[0] != "original" {
		t.Fatal(v)
	}
}
