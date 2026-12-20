package edition

import (
	"context"
	"testing"
)

func TestEditionCatchup(t *testing.T) {
	e := NewEdition("rough")
	e.Replace("draft")
	r, s, err := e.WaitAfter(context.Background(), 0)
	if r != 1 || s != "draft" || err != nil {
		t.Fatal(r, s, err)
	}
	r, s = e.Current()
	if r != 1 || s != "draft" {
		t.Fatal(r, s)
	}
}
