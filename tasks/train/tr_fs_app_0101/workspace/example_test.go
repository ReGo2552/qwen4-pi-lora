package main

import (
	"slices"
	"testing"
)

func TestExamplereadStallMaps(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"вход A\nвход A\nвыход A\nвыход A\nвход A", []string{"A=2"}},
	}
	for _, check := range table {
		got := readStallMaps(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
