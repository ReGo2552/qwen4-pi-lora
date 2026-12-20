package quietsink

import (
	"sync/atomic"
	"testing"
)

func TestFinishAfterWork(t *testing.T) {
	var h Hanger
	in := make(chan int, 2)
	in <- 1
	in <- 2
	close(in)
	var done atomic.Int64
	at := int64(-1)
	h.Run(in, 2, func(int) { done.Add(1) }, func() { at = done.Load() })
	if at != 2 || h.Started() != 2 {
		t.Fatal(at, h.Started())
	}
}
