package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestExternalBundleMethods(t *testing.T) {
	cases := []struct {
		input string
		want  string
		bad   bool
	}{
		{input: "[{\"Name\":\"rack/p\",\"Text\":\"œ\",\"Stored\":true},{\"Name\":\"q\",\"Stored\":true}]", want: "rack/p:store:2\nq:store:0", bad: false},
		{input: "[{\"Name\":\"../a\"}]", want: "", bad: true},
		{input: "[{\"Name\":\"d\",\"Text\":\"11\"}]", want: "d:deflate:2", bad: false},
	}
	for i, c := range cases {
		t.Run(testLabel(i, c.input), func(t *testing.T) {
			got, err := BundleMethods(c.input)
			if c.bad {
				if err == nil {
					t.Fatalf("input %q: expected error, got %q", c.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: %v", c.input, err)
			}
			if got != c.want {
				t.Errorf("input %q: got %q, want %q", c.input, got, c.want)
			}
		})
	}
}

// STREAM
type stopBundleMethodsWriter struct{}

func (stopBundleMethodsWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestIrregularBundleMethodsIO(t *testing.T) {
	data := []byte{91, 123, 34, 78, 97, 109, 101, 34, 58, 34, 114, 97, 99, 107, 47, 112, 34, 44, 34, 84, 101, 120, 116, 34, 58, 34, 197, 147, 34, 44, 34, 83, 116, 111, 114, 101, 100, 34, 58, 116, 114, 117, 101, 125, 44, 123, 34, 78, 97, 109, 101, 34, 58, 34, 113, 34, 44, 34, 83, 116, 111, 114, 101, 100, 34, 58, 116, 114, 117, 101, 125, 93}
	var err error
	var out bytes.Buffer
	err = ConvertBundleMethods(iotest.OneByteReader(bytes.NewReader(data)), &out)
	if err != nil || out.String() != "rack/p:store:2\nq:store:0" {
		t.Fatalf("one byte reads: %q, %v", out.String(), err)
	}
	err = ConvertBundleMethods(strings.NewReader(string(data)), stopBundleMethodsWriter{})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure was not propagated: %v", err)
	}
}

func TestRealZIPPayload(t *testing.T) {
	var b bytes.Buffer
	v := []bundleItem{{Name: "one", Text: "kept", Stored: true}, {Name: "two", Text: "compressed content", Stored: false}}
	if e := BuildPosterBundle(&b, v); e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if e != nil {
		t.Fatal(e)
	}
	if len(z.File) != len(v) {
		t.Fatal(len(z.File))
	}
	for i, f := range z.File {
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		p, e := io.ReadAll(r)
		r.Close()
		if e != nil || string(p) != v[i].Text || f.Name != v[i].Name {
			t.Fatalf("entry %d: name=%s body=%q err=%v", i, f.Name, p, e)
		}
	}
}
