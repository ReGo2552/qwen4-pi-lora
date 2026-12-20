package bucketshutter

import (
	"context"
	"testing"
)

func TestZeroTotalIsARealSeries(t *testing.T) {
	in := make(chan int, 2)
	in <- 3
	in <- -3
	close(in)
	out := make(chan int, 1)
	if e := Collect(context.Background(), in, nil, out); e != nil || len(out) != 1 || <-out != 0 {
		t.Fatal("missing accumulated record")
	}
}
