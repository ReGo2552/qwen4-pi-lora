package firsttile

import (
	"context"
	"errors"
	"testing"
)

func TestUsefulMirror(t *testing.T) {
	read := func(context.Context) (string, error) { return "image", nil }
	v, e := Fetch(context.Background(), []Reader{read})
	if v != "image" || e != nil {
		t.Fatal(v, e)
	}
	_, e = Fetch(context.Background(), nil)
	if !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
