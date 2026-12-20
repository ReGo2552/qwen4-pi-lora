package main

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func makeNotebook(t *testing.T, name, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	g := gzip.NewWriter(&b)
	g.Name = name
	if _, e := g.Write([]byte(s)); e != nil {
		t.Fatal(e)
	}
	if e := g.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestExampleNotebook(t *testing.T) {
	var w bytes.Buffer
	e := ListNotebooks(bytes.NewReader(makeNotebook(t, "map", "a\nb")), &w)
	if e != nil || w.String() != "map\t3\t2\n" {
		t.Fatalf("%q %v", w.String(), e)
	}
}
