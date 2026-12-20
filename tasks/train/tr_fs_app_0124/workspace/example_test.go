package main

import (
	"slices"
	"testing"
)

func TestExamplereadFoldLedger(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"1 2 3 4 5\nleft 2", []string{"5,5,5"}},
	}
	for _, check := range table {
		got := readFoldLedger(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
