package main

import (
	"slices"
	"testing"
)

func TestExamplereadSealGroups(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"a\nb\nc\nc b\nb a", []string{"1,2,3,4,5"}},
	}
	for _, check := range table {
		got := readSealGroups(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}
