package displaycache

import (
	"strconv"
	"testing"
)

func TestMemoized(t *testing.T) {
	c := New()
	n := 0
	build := func() string { n++; return strconv.Itoa(n) }
	if c.Read("play", build) != "1" || c.Read("play", build) != "1" {
		t.Fatal("not memoized")
	}
	c.Forget("play")
	if c.Read("play", build) != "2" {
		t.Fatal("not invalidated")
	}
}
