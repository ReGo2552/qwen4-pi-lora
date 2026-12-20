package thumbnailpool

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestNextImageDoesNotReuseLiveMemory(t *testing.T) {
	s := New(4)
	src := []byte("golden")
	s.Store("a", src)
	src[0] = 'x'
	s.Store("b", []byte("ink"))
	old, ok := s.Pull("a")
	if !ok || string(old) != "gold" {
		t.Fatalf("second thumbnail changed first: %q", old)
	}
	old[0] = 'z'
	v, _ := s.Pull("a")
	if string(v) != "gold" {
		t.Fatal(v)
	}
	if !slices.Equal(s.Names(), []string{"a", "b"}) {
		t.Fatal(s.Names())
	}
}
func TestConcurrentPages(t *testing.T) {
	s := New(4)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) { defer wg.Done(); k := fmt.Sprintf("%02d", i); s.Store(k, []byte(k+k)) }(i)
	}
	wg.Wait()
	for _, key := range s.Names() {
		v, _ := s.Pull(key)
		if string(v) != key+key {
			t.Fatal(key, string(v))
		}
	}
}
