package main

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestHoldoutAlbum(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows [][2]string
		want string
	}{{"same leaf", [][2]string{{"south/day/a.JpEg", "apple"}, {"north/day/q.png", "a"}, {"north/day/q.png", "b"}, {"south/day/a.txt", "t"}, {"walk,otter/s.jpg", "12"}}, "north/day,2,2\nsouth/day,1,5\n\"walk,otter\",1,2\n"}, {"empty", [][2]string{{"nothing/", ""}, {"p.txt", "z"}}, ""}} {
		t.Run(tc.name, func(t *testing.T) {
			d := holdoutAlbum(t, tc.rows)
			var w bytes.Buffer
			if e := IndexAlbum(bytes.NewReader(d), int64(len(d)), &w); e != nil || w.String() != tc.want {
				t.Fatalf("%q != %q err=%v", w.String(), tc.want, e)
			}
		})
	}
	var w bytes.Buffer
	if e := IndexAlbum(bytes.NewReader([]byte("foo")), 3, &w); e == nil {
		t.Fatal("not a ZIP")
	}
}
func holdoutAlbum(t *testing.T, entries [][2]string) []byte {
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
