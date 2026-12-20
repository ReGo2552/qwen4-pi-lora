package requestbodycopy

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type markedReader struct {
	io.Reader
	onClose func()
}

func (m markedReader) Close() error { m.onClose(); return nil }

func RequestBodyCopy(raw string) (string, error) {

	mode, payload, _ := strings.Cut(raw, "|")
	live := strings.NewReader(payload)
	closed := 0
	r := new(http.Request)
	switch mode {
	case "nil":
	case "nobody":
		r.Body = http.NoBody
	default:
		r.Body = io.NopCloser(live)
	}
	if mode == "repeat" {
		r.GetBody = func() (io.ReadCloser, error) {
			return markedReader{strings.NewReader("copy:" + payload), func() { closed++ }}, nil
		}
	}
	if mode == "error" {
		r.GetBody = func() (io.ReadCloser, error) { return nil, io.ErrClosedPipe }
	}
	b, e := CopyBody(r)
	result := string(b)
	if e != nil {
		result = "err"
	}
	return fmt.Sprintf("%s/%d/%d", result, live.Len(), closed), nil

}
func TestRegularRepeatable(t *testing.T) {
	input := "repeat|abc"
	got, err := RequestBodyCopy(input)
	if err != nil {
		t.Fatalf("repeatable: %v", err)
	}
	const expected = "copy:abc/3/1"
	if got != expected {
		t.Errorf("repeatable: got %q; want %q", got, expected)
	}
}

func TestRegularOneShot(t *testing.T) {
	input := "one|xyz"
	got, err := RequestBodyCopy(input)
	if err != nil {
		t.Fatalf("one shot: %v", err)
	}
	const expected = "err/3/0"
	if got != expected {
		t.Errorf("one shot: got %q; want %q", got, expected)
	}
}

func TestRegularNone(t *testing.T) {
	input := "nobody|x"
	got, err := RequestBodyCopy(input)
	if err != nil {
		t.Fatalf("none: %v", err)
	}
	const expected = "/1/0"
	if got != expected {
		t.Errorf("none: got %q; want %q", got, expected)
	}
}
