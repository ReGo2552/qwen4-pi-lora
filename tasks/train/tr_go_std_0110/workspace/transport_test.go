package inklinedemerits

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestFramedDocumentsKeepOrder(t *testing.T) {
	var in, out bytes.Buffer
	for _, text := range []string{"WIDTH 4\nWORD f 5", "WIDTH 6\nWORD a 3\nWORD b 2\nWORD c 1", "WIDTH 6\nWORD a 3\nWORD b 2\nWORD c 1"} {
		fmt.Fprintf(&in, "%d:%s,", len(text), text)
	}
	if err := Frames(&in, &out); err != nil {
		t.Fatal(err)
	}
	rd := json.NewDecoder(&out)
	for _, expected := range []any{nil, "a b\nc", "a b\nc"} {
		var got any
		if err := rd.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got != expected {
			t.Errorf("frame: %#v want %#v", got, expected)
		}
	}
	var extra any
	if err := rd.Decode(&extra); err != io.EOF {
		t.Fatalf("trailing result: %v", err)
	}
}
func TestBrokenFrame(t *testing.T) {
	for _, sample := range []string{"x:", "02:ab,", "1048577:", "3:ab", "1:a;", "1:", "123", "0:."} {
		var out bytes.Buffer
		if err := Frames(strings.NewReader(sample), &out); err == nil {
			t.Errorf("accepted %q", sample)
		}
		if out.Len() != 0 {
			t.Errorf("incomplete frame produced %q", out.String())
		}
	}
}
func TestEmptyQueue(t *testing.T) {
	var out bytes.Buffer
	if err := Frames(strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("empty queue: %q", out.String())
	}
}
