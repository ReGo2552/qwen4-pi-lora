package colortoll

import (
	"context"
	"testing"
)

func TestOncePerGauge(t *testing.T) {
	c := make(chan int, 2)
	c <- 3
	c <- 90
	close(c)
	r, e := Census(context.Background(), [3]<-chan int{nil, c, nil})
	if r != (Sample{3, 1}) || e != nil {
		t.Fatal(r, e)
	}
}
