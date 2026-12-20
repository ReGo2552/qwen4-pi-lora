package main

import (
	"archive/zip"
	"bytes"
	"testing"
)

func album(t *testing.T, entries [][2]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, e := range entries {
		w, err := z.Create(e[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(e[1])); err != nil {
			t.Fatal(err)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestExampleAlbum(t *testing.T) {
	d := album(t, [][2]string{{"set/a.jpg", "abc"}, {"cover.PNG", "12345"}})
	var w bytes.Buffer
	if e := IndexAlbum(bytes.NewReader(d), int64(len(d)), &w); e != nil || w.String() != ".,1,5\nset,1,3\n" {
		t.Fatalf("%q %v", w.String(), e)
	}
}
