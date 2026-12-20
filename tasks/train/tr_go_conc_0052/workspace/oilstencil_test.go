package oilstencil

import (
	"strings"
	"sync"
	"testing"
)

func TestConcurrentGlyphs(t *testing.T) {
	p := New(strings.NewReader("abcdef"))
	start := make(chan struct{})
	var w sync.WaitGroup
	for j := 0; j < 6; j++ {
		w.Add(1)
		go func(i int) {
			defer w.Done()
			<-start
			for k := 0; k < 32; k++ {
				v, e := p.ReadAt(int64(i))
				if e != nil || v != "abcdef"[i] {
					t.Errorf("pos=%d got %d,%v", i, v, e)
					return
				}
			}
		}(j)
	}
	close(start)
	w.Wait()
}
