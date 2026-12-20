package captionpipe

import (
	"context"
	"testing"
)

func TestCaptionSpaces(t *testing.T) {
	src := make(chan string, 3)
	dst := make(chan string, 2)
	src <- " Star "
	src <- "   "
	src <- " Moon"
	close(src)
	n, err := Pump(context.Background(), src, dst)
	if n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if <-dst != "Star" || <-dst != "Moon" {
		t.Fatal(n)
	}
}
