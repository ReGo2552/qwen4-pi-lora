package main

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestExampleGallery(t *testing.T) {
	f := fstest.MapFS{"exhibit.json": {}, "tea/exhibit.json": {}, "tea/poster.txt": {}}
	v, e := DiscoverExhibits(f, ".")
	if e != nil || !slices.Equal(v, []string{".", "tea"}) {
		t.Errorf("%v %v", v, e)
	}
}
