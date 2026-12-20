package atlaspass

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type page struct {
	*strings.Reader
	closed int
}

func (p *page) Close() error { p.closed++; return nil }
func TestFailedPageCloses(t *testing.T) {
	p := &page{Reader: strings.NewReader("a")}
	src := make(chan Page, 1)
	src <- p
	close(src)
	mark := errors.New("bad print")
	e := Run(context.Background(), src, func(io.Reader) error { return mark })
	if e != mark || p.closed != 1 {
		t.Fatalf("err=%v closes=%d", e, p.closed)
	}
}
