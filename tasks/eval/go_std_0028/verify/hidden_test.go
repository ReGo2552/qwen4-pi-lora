package main

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
)

func TestHoldoutExhibits(t *testing.T) {
	f := fstest.MapFS{"rooms/common/exhibit.json": {}, "rooms/exhibit.json": {}, "rooms/hidden/.nolist": {}, "rooms/hidden/exhibit.json": {}, "rooms/hidden/child/exhibit.json": {}, "rooms/show/.nolist/note": {}, "rooms/show/exhibit.json": {}, "rooms/file": {}, "elsewhere/exhibit.json": {}, "rooms/link/exhibit.json": {Mode: fs.ModeSymlink, Data: []byte("ignored")}}
	v, e := DiscoverExhibits(f, "rooms")
	if e != nil || !slices.Equal(v, []string{".", "common", "show"}) {
		t.Errorf("%v %v", v, e)
	}
	v, e = DiscoverExhibits(f, "rooms/hidden")
	if e != nil || len(v) != 0 {
		t.Errorf("hidden root: %v %v", v, e)
	}
	for _, p := range []string{"rooms/file", "missing"} {
		if _, e := DiscoverExhibits(f, p); e == nil {
			t.Errorf("expected error for %s", p)
		}
	}
}
