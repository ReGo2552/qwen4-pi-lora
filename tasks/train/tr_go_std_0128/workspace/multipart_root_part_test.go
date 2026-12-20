package multipartrootpart

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"
)

func MultipartRootPart(raw string) (string, error) {

	args := strings.Split(raw, "|")
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.SetBoundary("offline-proof")
	for _, def := range args[1:] {
		id, txt, _ := strings.Cut(def, "=")
		h := textproto.MIMEHeader{"Content-Id": {id}}
		p, _ := form.CreatePart(h)
		_, _ = io.WriteString(p, txt)
	}
	_ = form.Close()
	return RelatedRoot(&body, "offline-proof", args[0])

}
func TestRegularRootNotFirst(t *testing.T) {
	input := "p|<q>=cover|<p>=report"
	got, err := MultipartRootPart(input)
	if err != nil {
		t.Fatalf("root not first: %v", err)
	}
	const expected = "report"
	if got != expected {
		t.Errorf("root not first: got %q; want %q", got, expected)
	}
}

func TestRegularFirstDefault(t *testing.T) {
	input := "|q=one|p=two"
	got, err := MultipartRootPart(input)
	if err != nil {
		t.Fatalf("first default: %v", err)
	}
	const expected = "one"
	if got != expected {
		t.Errorf("first default: got %q; want %q", got, expected)
	}
}

func TestRegularDuplicateTarget(t *testing.T) {
	input := "x|x=a|<x>=b"
	got, err := MultipartRootPart(input)
	if err == nil {
		t.Fatalf("invalid duplicate target: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
