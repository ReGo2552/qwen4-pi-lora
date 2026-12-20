package main

import (
	"bytes"
	"compress/gzip"
	"testing"
	"testing/iotest"
)

func TestHoldoutNotebooks(t *testing.T) {
	normal := holdoutBook(t, "A", "x\n")
	blank := holdoutBook(t, "", "")
	last := holdoutBook(t, "K", "猫")
	d := append(append(append([]byte(nil), normal...), blank...), last...)
	var w bytes.Buffer
	if e := ListNotebooks(iotest.OneByteReader(bytes.NewReader(d)), &w); e != nil || w.String() != "A\t2\t1\n-\t0\t0\nK\t3\t1\n" {
		t.Errorf("member rows: %q, err=%v", w.String(), e)
	}
	w.Reset()
	if e := ListNotebooks(bytes.NewReader(nil), &w); e != nil || w.Len() != 0 {
		t.Errorf("empty: %q %v", w.String(), e)
	}
	w.Reset()
	d = append(append([]byte(nil), normal...), last[:len(last)-3]...)
	if e := ListNotebooks(bytes.NewReader(d), &w); e == nil || w.String() != "A\t2\t1\n" {
		t.Errorf("truncated member: %q %v", w.String(), e)
	}
}
func holdoutBook(t *testing.T, name, s string) []byte {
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
