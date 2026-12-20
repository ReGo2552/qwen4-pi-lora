package rollwriter

import (
	"bytes"
	"testing"
)

func TestCompletePage(t *testing.T) {
	var dst bytes.Buffer
	tape := New(&dst)
	if e := tape.Record([]string{"order", "total"}); e != nil {
		t.Fatal(e)
	}
	if dst.String() != "order\ntotal\n" || tape.Written() != 1 {
		t.Fatal(dst.String(), tape.Written())
	}
}
