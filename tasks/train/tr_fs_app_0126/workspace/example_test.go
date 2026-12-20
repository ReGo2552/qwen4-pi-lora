package main

import (
	"slices"
	"testing"
)

func TestExamplereadGalleryRoute(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"A B C D\nC B", []string{"cw:2", "ccw:1"}},
	}
	for _, check := range table {
		got := readGalleryRoute(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
