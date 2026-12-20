package main

import (
	"slices"
	"testing"
)

func TestExamplereadMosaicNails(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"-1 5 -1", []string{"1-1:-1"}},
	}
	for _, check := range table {
		got := readMosaicNails(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
